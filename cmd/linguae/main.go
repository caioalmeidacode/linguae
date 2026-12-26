package main

import (
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"

	"linguae/internal/api"
	"linguae/internal/course"
	"linguae/internal/jsonfile"
	"linguae/internal/server"
	"linguae/internal/shell"
	"linguae/internal/store"
	"linguae/internal/voice"
	"linguae/web"
)

var contentTypes = map[string]string{
	".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8",
	".ogg": "audio/ogg", ".svg": "image/svg+xml", ".woff2": "font/woff2",
}

func main() {
	noWindow := flag.Bool("no-window", false, "serve the interface without opening a window")
	dataFlag := flag.String("data", "", "data folder")
	portFlag := flag.Int("port", 0, "fixed local port")
	flag.Parse()

	root := shell.DataRoot()
	if *dataFlag != "" {
		root = *dataFlag
	}
	os.MkdirAll(root, 0o755)

	if shell.ReuseRunningInstance(root, *noWindow) {
		return
	}

	lessons, err := course.Load()
	if err != nil {
		shell.Fatal("Could not read the course:\n" + err.Error())
	}
	data, err := store.Open(root)
	if err != nil {
		shell.Fatal("Could not open the data folder:\n" + err.Error())
	}

	key := make([]byte, 16)
	rand.Read(key)
	app := &api.App{
		Root: root, Token: hex.EncodeToString(key), Course: lessons, Store: data, Events: &server.Hub{},
		Voices: voice.New(web.Files, func() string { return data.Settings().Latin }),
	}
	mux := http.NewServeMux()
	app.Register(mux)
	files := http.FileServer(http.FS(web.Files))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ext := path.Ext(r.URL.Path)
		if kind := contentTypes[ext]; kind != "" {
			w.Header().Set("Content-Type", kind)
		}
		w.Header().Set("Cache-Control", "no-cache")
		if ext == ".woff2" {
			w.Header().Set("Cache-Control", "public, max-age=31536000")
		}
		files.ServeHTTP(w, r)
	})

	ln, err := server.Listen(*portFlag)
	if err != nil {
		shell.Fatal("Could not start the local server:\n" + err.Error())
	}
	port := ln.Addr().(*net.TCPAddr).Port
	jsonfile.Write(filepath.Join(root, "session.json"), shell.Session{Port: port, Token: app.Token})

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)

	url := fmt.Sprintf("http://127.0.0.1:%d/?t=%s", port, app.Token)
	if *noWindow {
		fmt.Println("Linguae running at", url)
		select {}
	}

	shell.OpenWindow(root, url)
	shell.StartIconFixer()
	waitUntilIdle(data, app.Events)
	os.Remove(filepath.Join(root, "session.json"))
}

func waitUntilIdle(data *store.Store, events *server.Hub) {
	start := time.Now()
	for {
		time.Sleep(2 * time.Second)
		ever, idle, count := events.Status()
		if count > 0 {
			continue
		}
		if !ever && time.Since(start) < 90*time.Second {
			continue
		}
		if ever && idle < 6*time.Second {
			continue
		}
		data.Flush()
		return
	}
}
