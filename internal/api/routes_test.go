package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"linguae/internal/course"
	"linguae/internal/server"
	"linguae/internal/store"
	"linguae/internal/voice"
)

type client struct {
	t   *testing.T
	mux *http.ServeMux
}

func (c client) call(method, path, body string, out any) int {
	c.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("X-Linguae", "key")
	w := httptest.NewRecorder()
	c.mux.ServeHTTP(w, r)
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			c.t.Fatalf("%s %s: %v in %s", method, path, err, w.Body)
		}
	}
	return w.Code
}

func open(t *testing.T) client {
	t.Helper()
	lessons, err := course.Load()
	if err != nil {
		t.Fatal(err)
	}
	data, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(data.Flush)
	files := fstest.MapFS{"voice/la/body.head.ogg": {}, "voice/fr/numbers.87.ogg": {}}
	app := &App{Token: "key", Course: lessons, Store: data, Events: &server.Hub{}, Voices: voice.New(files, func() string { return "classical" })}
	c := client{t, http.NewServeMux()}
	app.Register(c.mux)
	return c
}

func TestToken(t *testing.T) {
	c := open(t)
	w := httptest.NewRecorder()
	c.mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/state", nil))
	if w.Code != http.StatusForbidden {
		t.Errorf("without the token: %d", w.Code)
	}
}

func TestLanguage(t *testing.T) {
	c := open(t)
	var v struct {
		Language course.Language
		Entries  map[string]course.Entry
		Voices   map[string]string
		Same     map[string][]struct{ Lang, Word, Voice string }
	}
	if code := c.call("GET", "/api/language/en", "", &v); code != http.StatusOK {
		t.Fatal(code)
	}
	if len(v.Language.Modules) != 11 || v.Entries["en.body.head"].Word != "head" {
		t.Errorf("%d modules, %+v", len(v.Language.Modules), v.Entries["en.body.head"])
	}
	if same := v.Same["en.body.head"]; len(same) != 3 || same[0].Word != "caput" || same[0].Voice != "voice/la/body.head.ogg" {
		t.Errorf("head in the other languages: %+v", same)
	}
	if code := c.call("GET", "/api/language/xx", "", nil); code == http.StatusOK {
		t.Error("an unknown language was served")
	}
}

func TestLesson(t *testing.T) {
	c := open(t)
	type exercise struct {
		N     int
		Mode  string
		Pairs []struct{ Entry string }
	}
	var state struct {
		Total    int
		Exercise *exercise
	}
	if code := c.call("POST", "/api/session", `{"lang":"la","mode":"lesson","module":"body","lesson":0}`, &state); code != http.StatusOK {
		t.Fatal(code)
	}
	if state.Exercise == nil || state.Exercise.Mode != "card" {
		t.Fatalf("the lesson starts with %+v", state.Exercise)
	}
	var open struct{ Session *struct{ Exercise exercise } }
	c.call("GET", "/api/state", "", &open)
	if open.Session == nil || open.Session.Exercise.N != state.Exercise.N {
		t.Errorf("the open lesson is not in the state: %+v", open.Session)
	}
	if code := c.call("POST", "/api/session/answer", `{"n":999}`, nil); code == http.StatusOK {
		t.Error("an answer to another question was taken")
	}
	x := state.Exercise
	for range 400 {
		body, _ := json.Marshal(map[string]any{"n": x.N, "skip": x.Mode != "card" && x.Mode != "pairs"})
		var r struct {
			Next    *exercise
			Summary *struct{ Words []struct{ Entry string } }
		}
		if code := c.call("POST", "/api/session/answer", string(body), &r); code != http.StatusOK {
			t.Fatal(code)
		}
		if r.Summary != nil {
			if len(r.Summary.Words) == 0 {
				t.Error("the lesson taught nothing")
			}
			var after struct {
				Session   any
				Languages []struct{ Known int }
			}
			c.call("GET", "/api/state", "", &after)
			if after.Session != nil || after.Languages[0].Known != len(r.Summary.Words) {
				t.Errorf("after the lesson: %+v", after)
			}
			return
		}
		x = r.Next
	}
	t.Error("the lesson never ends")
}

func TestLeave(t *testing.T) {
	c := open(t)
	c.call("POST", "/api/session", `{"lang":"fr","mode":"exam"}`, nil)
	c.call("DELETE", "/api/session", "", nil)
	var state struct{ Session any }
	if c.call("GET", "/api/state", "", &state); state.Session != nil {
		t.Error("the exam is still open")
	}
}

func TestNumber(t *testing.T) {
	c := open(t)
	var list []spokenNumber
	if code := c.call("GET", "/api/number/87", "", &list); code != http.StatusOK || len(list) != 4 {
		t.Fatal(code, list)
	}
	if list[0].Text != "octōgintā septem" || list[0].Roman != "LXXXVII" {
		t.Errorf("%+v", list[0])
	}
	if list[2].Romaji != "hachijūnana" || list[3].Text != "quatre-vingt-sept" || list[3].Voice == "" {
		t.Errorf("%+v %+v", list[2], list[3])
	}
	for _, n := range []string{"-1", "1000000", "x"} {
		if code := c.call("GET", "/api/number/"+n, "", nil); code == http.StatusOK {
			t.Errorf("%s was read", n)
		}
	}
}

func TestSettings(t *testing.T) {
	c := open(t)
	var v store.Settings
	if code := c.call("PUT", "/api/settings", `{"meanings":"pt","latin":"church"}`, &v); code != http.StatusOK || v.Latin != "church" || !v.Kana {
		t.Errorf("%d %+v", code, v)
	}
	for _, body := range []string{`{"latin":"other"}`, `{"language":"de"}`, `{"speed":9}`} {
		if code := c.call("PUT", "/api/settings", body, nil); code == http.StatusOK {
			t.Errorf("%s was accepted", body)
		}
	}
	if code := c.call("POST", "/api/open-link", `{"url":"https://example.com"}`, nil); code == http.StatusOK {
		t.Error("an unknown link was opened")
	}
}
