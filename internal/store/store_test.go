package store

import (
	"os"
	"path/filepath"
	"testing"

	"linguae/internal/memory"
	"linguae/internal/session"
)

func TestProgressSurvivesARestart(t *testing.T) {
	root := t.TempDir()
	s, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	s.Review("la.body.head", memory.Good, 100)
	s.Review("ja.body.head", memory.Good, 100)
	s.SaveTest(session.Test{Lang: "la", Mode: "test", Scope: "body", Right: 18, Total: 20})
	v := s.Settings()
	v.Meanings = "pt"
	if err := s.SetSettings(v); err != nil {
		t.Fatal(err)
	}
	s.Flush()
	again, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if again.Card("la.body.head") != s.Card("la.body.head") || again.Settings() != v || len(again.Tests("la")) != 1 {
		t.Error("something was lost")
	}
	if n := again.Forget("la", ""); n != 1 || again.Card("la.body.head").Known() || !again.Card("ja.body.head").Known() || len(again.Tests("la")) != 0 {
		t.Error("forgetting latin went wrong")
	}
}

func TestBrokenFileIsSetAside(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "progress.json"), []byte("{"), 0o644)
	if _, err := Open(root); err == nil {
		t.Fatal("a broken file was accepted")
	}
	if s, err := Open(root); err != nil || s.Card("la.body.head").Known() {
		t.Fatal("the next start should be clean")
	}
	if kept, _ := filepath.Glob(filepath.Join(root, "progress.json.corrupt-*")); len(kept) != 1 {
		t.Error("the broken file was not kept")
	}
}

func TestSettingsAreChecked(t *testing.T) {
	s, _ := Open(t.TempDir())
	for _, change := range []func(*Settings){
		func(v *Settings) { v.Meanings = "fr" }, func(v *Settings) { v.Latin = "x" }, func(v *Settings) { v.Speed = 9 },
	} {
		v := s.Settings()
		change(&v)
		if s.SetSettings(v) == nil {
			t.Errorf("accepted %+v", v)
		}
	}
}
