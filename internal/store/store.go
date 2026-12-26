package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"linguae/internal/jsonfile"
	"linguae/internal/memory"
	"linguae/internal/session"
)

const (
	saveDelay   = 400 * time.Millisecond
	dataVersion = 1
	keptTests   = 400
)

type Settings struct {
	Meanings string  `json:"meanings"`
	Latin    string  `json:"latin"`
	Kana     bool    `json:"kana"`
	Romaji   bool    `json:"romaji"`
	Autoplay bool    `json:"autoplay"`
	Speed    float64 `json:"speed"`
	Language string  `json:"language"`
}

func defaults() Settings {
	return Settings{Latin: "classical", Kana: true, Romaji: true, Autoplay: true, Speed: 1, Language: "la"}
}

type data struct {
	Version  int                    `json:"version"`
	Settings Settings               `json:"settings"`
	Cards    map[string]memory.Card `json:"cards"`
	Tests    []session.Test         `json:"tests"`
}

type Store struct {
	mu    sync.Mutex
	path  string
	data  data
	timer *time.Timer
}

func Open(root string) (*Store, error) {
	s := &Store{path: filepath.Join(root, "progress.json"), data: data{Settings: defaults()}}
	err := jsonfile.Read(s.path, &s.data)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		backup := s.path + ".corrupt-" + time.Now().Format("20060102-150405")
		os.Rename(s.path, backup)
		return nil, fmt.Errorf("progress.json is invalid, moved to %s: %w", filepath.Base(backup), err)
	}
	if s.data.Cards == nil {
		s.data.Cards = map[string]memory.Card{}
	}
	s.data.Version = dataVersion
	return s, nil
}

func (s *Store) Settings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data.Settings
}

func (s *Store) SetSettings(v Settings) error {
	switch {
	case v.Meanings != "" && v.Meanings != "pt" && v.Meanings != "en":
		return errors.New("meanings must be pt or en")
	case v.Latin != "classical" && v.Latin != "church":
		return errors.New("latin must be classical or church")
	case v.Speed < 0.5 || v.Speed > 1.5:
		return errors.New("speed must be between 0.5 and 1.5")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Settings = v
	s.scheduleSave()
	return nil
}

func (s *Store) Card(id string) memory.Card {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data.Cards[id]
}

func (s *Store) Cards(lang string) map[string]memory.Card {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]memory.Card{}
	for id, c := range s.data.Cards {
		if strings.HasPrefix(id, lang+".") {
			out[id] = c
		}
	}
	return out
}

func (s *Store) Review(id string, r memory.Rating, day int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Cards[id] = s.data.Cards[id].Review(r, day)
	s.scheduleSave()
}

func (s *Store) SaveTest(t session.Test) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Tests = append(s.data.Tests, t)
	if extra := len(s.data.Tests) - keptTests; extra > 0 {
		s.data.Tests = s.data.Tests[extra:]
	}
	s.scheduleSave()
}

func (s *Store) Tests(lang string) []session.Test {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []session.Test{}
	for i := len(s.data.Tests) - 1; i >= 0; i-- {
		if s.data.Tests[i].Lang == lang {
			out = append(out, s.data.Tests[i])
		}
	}
	return out
}

func (s *Store) Forget(lang, module string) int {
	prefix := lang + "."
	if module != "" {
		prefix += module + "."
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for id := range s.data.Cards {
		if strings.HasPrefix(id, prefix) {
			delete(s.data.Cards, id)
			n++
		}
	}
	kept := s.data.Tests[:0]
	for _, t := range s.data.Tests {
		if t.Lang != lang || (module != "" && t.Scope != module) {
			kept = append(kept, t)
		}
	}
	s.data.Tests = kept
	s.scheduleSave()
	return n
}

func (s *Store) scheduleSave() {
	if s.timer != nil {
		s.timer.Stop()
	}
	s.timer = time.AfterFunc(saveDelay, s.Flush)
}

func (s *Store) Flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	jsonfile.Write(s.path, s.data)
}
