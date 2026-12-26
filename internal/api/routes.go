package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"linguae/internal/course"
	"linguae/internal/memory"
	"linguae/internal/numbers"
	"linguae/internal/server"
	"linguae/internal/session"
	"linguae/internal/shell"
	"linguae/internal/store"
	"linguae/internal/voice"
)

type App struct {
	Root   string
	Token  string
	Course *course.Course
	Store  *store.Store
	Voices *voice.Set
	Events *server.Hub

	mu      sync.Mutex
	session *session.Session
}

var links = []string{"https://www.youtube.com/watch?v=", "https://game-icons.net", "https://voicevox.hiroshiba.jp"}

func (a *App) Register(mux *http.ServeMux) {
	handle := func(pattern string, h http.HandlerFunc) { mux.HandleFunc(pattern, a.guard(h)) }
	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("linguae")) })
	handle("GET /api/events", a.events)
	handle("GET /api/state", a.state)
	handle("GET /api/language/{code}", a.language)
	handle("GET /api/number/{n}", a.number)
	handle("PUT /api/settings", a.settings)
	handle("POST /api/session", a.start)
	handle("POST /api/session/answer", a.answer)
	handle("DELETE /api/session", a.leave)
	handle("POST /api/forget", a.forget)
	handle("POST /api/open-data", a.openData)
	handle("POST /api/open-link", a.openLink)
}

func (a *App) guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t := r.Header.Get("X-Linguae")
		if t == "" {
			t = r.URL.Query().Get("t")
		}
		if t != a.Token {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h(w, r)
	}
}

func read(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(v)
}

func (a *App) events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "stream unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	a.Events.Join()
	defer a.Events.Leave()
	fmt.Fprint(w, "retry: 1500\n\n")
	fl.Flush()
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
			fmt.Fprint(w, ": ping\n\n")
			fl.Flush()
		}
	}
}

type languageSummary struct {
	Code   string  `json:"code"`
	Name   string  `json:"name"`
	Native string  `json:"native"`
	Words  int     `json:"words"`
	Known  int     `json:"known"`
	Due    int     `json:"due"`
	Recall float64 `json:"recall"`
}

func (a *App) summaries() []languageSummary {
	day := memory.Day(time.Now())
	var out []languageSummary
	for _, l := range a.Course.Languages {
		s := languageSummary{Code: l.Code, Name: l.Name, Native: l.Native}
		cards := a.Store.Cards(l.Code)
		for _, e := range a.Course.LanguageEntries(l) {
			s.Words++
			c := cards[e.ID]
			if !c.Known() {
				continue
			}
			s.Known++
			s.Recall += c.Recall(day)
			if c.Due <= day {
				s.Due++
			}
		}
		s.Recall /= float64(s.Words)
		out = append(out, s)
	}
	return out
}

func (a *App) state(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := map[string]any{
		"dataDir": a.Root, "settings": a.Store.Settings(), "languages": a.summaries(), "voices": a.Voices.Count(),
	}
	if a.session != nil {
		if st := a.session.State(); st.Exercise != nil {
			out["session"] = st
		}
	}
	server.WriteJSON(w, out)
}

type card struct {
	Recall    float64 `json:"recall"`
	Stability float64 `json:"stability"`
	In        int     `json:"in"`
	Reviews   int     `json:"reviews"`
	Lapses    int     `json:"lapses"`
}

type sibling struct {
	Lang   string        `json:"lang"`
	Word   string        `json:"word"`
	Ruby   []course.Ruby `json:"ruby,omitempty"`
	Romaji string        `json:"romaji,omitempty"`
	Voice  string        `json:"voice,omitempty"`
}

func (a *App) language(w http.ResponseWriter, r *http.Request) {
	l := a.Course.Language(r.PathValue("code"))
	if l == nil {
		server.WriteError(w, errors.New("unknown language"))
		return
	}
	day := memory.Day(time.Now())
	known := a.Store.Cards(l.Code)
	entries := map[string]*course.Entry{}
	cards := map[string]card{}
	voices := map[string]string{}
	same := map[string][]sibling{}
	for _, e := range a.Course.LanguageEntries(l) {
		entries[e.ID] = e
		if c := known[e.ID]; c.Known() {
			cards[e.ID] = card{c.Recall(day), c.Stability, c.Due - day, c.Reviews, c.Lapses}
		}
		if v := a.Voices.Find(e.ID); v != "" {
			voices[e.ID] = v
		}
		for _, o := range a.Course.Same(e) {
			same[e.ID] = append(same[e.ID], sibling{o.Lang, o.Word, o.Ruby, o.Romaji, a.Voices.Find(o.ID)})
		}
	}
	for _, m := range l.Modules {
		for _, s := range m.Sentences {
			if v := a.Voices.Find(s.ID); v != "" {
				voices[s.ID] = v
			}
		}
	}
	server.WriteJSON(w, map[string]any{
		"language": l, "entries": entries, "cards": cards, "voices": voices, "same": same, "tests": a.Store.Tests(l.Code),
	})
}

type spokenNumber struct {
	Lang   string `json:"lang"`
	Text   string `json:"text"`
	Kana   string `json:"kana,omitempty"`
	Romaji string `json:"romaji,omitempty"`
	Roman  string `json:"roman,omitempty"`
	Voice  string `json:"voice,omitempty"`
}

func (a *App) number(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 0 || n > numbers.Max {
		server.WriteError(w, fmt.Errorf("the number must be between 0 and %d", numbers.Max))
		return
	}
	var out []spokenNumber
	for _, code := range course.Codes {
		word := numbers.Say(code, n)
		s := spokenNumber{Lang: code, Text: word.Text, Kana: word.Kana, Voice: a.Voices.Number(code, n)}
		if word.Kana != "" {
			s.Romaji = course.Romaji(word.Kana)
		}
		if code == course.Latin {
			s.Roman = numbers.Roman(n)
		}
		out = append(out, s)
	}
	server.WriteJSON(w, out)
}

func (a *App) settings(w http.ResponseWriter, r *http.Request) {
	v := a.Store.Settings()
	if err := read(r, &v); err != nil {
		server.WriteError(w, err)
		return
	}
	if a.Course.Language(v.Language) == nil {
		server.WriteError(w, errors.New("unknown language"))
		return
	}
	if err := a.Store.SetSettings(v); err != nil {
		server.WriteError(w, err)
		return
	}
	server.WriteJSON(w, v)
}

func (a *App) start(w http.ResponseWriter, r *http.Request) {
	var req session.Request
	if err := read(r, &req); err != nil {
		server.WriteError(w, err)
		return
	}
	now := time.Now()
	seed := rand.New(rand.NewPCG(uint64(now.UnixNano()), 0x4c696e67))
	s, err := session.Start(a.Course, req, a.Store.Settings().Meanings != "en", a.Voices, a.Store, now, seed)
	if err != nil {
		server.WriteError(w, err)
		return
	}
	a.mu.Lock()
	a.session = s
	a.mu.Unlock()
	server.WriteJSON(w, s.State())
}

func (a *App) answer(w http.ResponseWriter, r *http.Request) {
	var g session.Given
	if err := read(r, &g); err != nil {
		server.WriteError(w, err)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == nil {
		server.WriteError(w, errors.New("no session is open"))
		return
	}
	res, err := a.session.Answer(g)
	if err != nil {
		server.WriteError(w, err)
		return
	}
	if res.Summary != nil {
		a.session = nil
		a.Store.Flush()
	}
	server.WriteJSON(w, res)
}

func (a *App) leave(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	a.session = nil
	a.mu.Unlock()
	server.WriteJSON(w, map[string]bool{"ok": true})
}

func (a *App) forget(w http.ResponseWriter, r *http.Request) {
	var v struct{ Lang, Module string }
	if err := read(r, &v); err != nil {
		server.WriteError(w, err)
		return
	}
	if a.Course.Language(v.Lang) == nil {
		server.WriteError(w, errors.New("unknown language"))
		return
	}
	n := a.Store.Forget(v.Lang, v.Module)
	a.Store.Flush()
	server.WriteJSON(w, map[string]int{"words": n})
}

func (a *App) openData(w http.ResponseWriter, r *http.Request) {
	a.Store.Flush()
	shell.OpenPath(a.Root)
	server.WriteJSON(w, map[string]bool{"ok": true})
}

func (a *App) openLink(w http.ResponseWriter, r *http.Request) {
	var v struct{ URL string }
	if err := read(r, &v); err != nil {
		server.WriteError(w, err)
		return
	}
	for _, l := range links {
		if strings.HasPrefix(v.URL, l) {
			shell.OpenURL(v.URL)
			server.WriteJSON(w, map[string]bool{"ok": true})
			return
		}
	}
	server.WriteError(w, errors.New("this link is not allowed"))
}
