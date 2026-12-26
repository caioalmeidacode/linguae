package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"linguae/internal/course"
)

const (
	target = "web/img/pictures.svg"
	own    = "assets/pictures"
)

func main() {
	if len(os.Args) != 2 {
		fail("usage: go run ./tools/pictures icons.json (from the npm package @iconify-json/game-icons)")
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fail(err)
	}
	var set struct {
		Icons map[string]struct{ Body string }
	}
	if err := json.Unmarshal(raw, &set); err != nil {
		fail(err)
	}
	c, err := course.Load()
	if err != nil {
		fail(err)
	}
	names := map[string]bool{}
	for _, l := range c.Languages {
		for _, m := range l.Modules {
			names[m.Picture] = true
		}
		for _, e := range c.LanguageEntries(l) {
			if e.Picture != "" {
				names[e.Picture] = true
			}
		}
	}
	bodies := map[string]string{}
	var list []string
	for n := range names {
		bodies[n] = drawing(n)
		if bodies[n] == "" {
			bodies[n] = set.Icons[n].Body
		}
		if bodies[n] == "" {
			fail("no picture called " + n)
		}
		list = append(list, n)
	}
	sort.Strings(list)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg">` + "\n")
	for _, n := range list {
		fmt.Fprintf(&b, `<symbol id="%s" viewBox="0 0 512 512">%s</symbol>`+"\n", n, bodies[n])
	}
	b.WriteString("</svg>\n")
	if err := os.WriteFile(target, []byte(b.String()), 0o644); err != nil {
		fail(err)
	}
	fmt.Println(len(list), "pictures in", target)
}

func drawing(name string) string {
	raw, err := os.ReadFile(filepath.Join(own, name+".svg"))
	if err != nil {
		return ""
	}
	_, inner, _ := strings.Cut(string(raw), ">")
	inner, _, _ = strings.Cut(inner, "</svg>")
	return inner
}

func fail(v any) {
	fmt.Fprintln(os.Stderr, v)
	os.Exit(1)
}
