package voice

import (
	"testing"
	"testing/fstest"
)

func TestFind(t *testing.T) {
	files := fstest.MapFS{
		"voice/la/body.head.ogg":        {},
		"voice/la/body.foot.ogg":        {},
		"voice/la-church/body.head.ogg": {},
		"voice/ja/body.s1.ogg":          {},
	}
	style := "classical"
	s := New(files, func() string { return style })
	check := func(id, want string) {
		t.Helper()
		if got := s.Find(id); got != want {
			t.Errorf("%s with %s latin: %q, want %q", id, style, got, want)
		}
	}
	check("la.body.head", "voice/la/body.head.ogg")
	check("ja.body.s1", "voice/ja/body.s1.ogg")
	check("ja.body.head", "")
	check("", "")
	style = "church"
	check("la.body.head", "voice/la-church/body.head.ogg")
	check("la.body.foot", "voice/la/body.foot.ogg")
}

func TestNumber(t *testing.T) {
	s := New(fstest.MapFS{"voice/fr/numbers.n7.ogg": {}, "voice/fr/numbers.87.ogg": {}}, func() string { return "classical" })
	for n, want := range map[int]string{7: "voice/fr/numbers.n7.ogg", 87: "voice/fr/numbers.87.ogg", 88: ""} {
		if got := s.Number("fr", n); got != want {
			t.Errorf("%d: %q, want %q", n, got, want)
		}
	}
}
