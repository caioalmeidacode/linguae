package course

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

func loaded(t *testing.T) *Course {
	t.Helper()
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func both(x Text) bool { return x.En != "" && x.Pt != "" }

func TestModules(t *testing.T) {
	c := loaded(t)
	want := []string{"body", "time", "colors", "greetings", "pronouns", "family", "actions", "money", "food", "weapons", "numbers"}
	for _, l := range c.Languages {
		var got []string
		for _, m := range l.Modules {
			got = append(got, m.ID)
			if !both(m.Title) || !both(m.About) || m.Picture == "" {
				t.Errorf("%s.%s: title, summary and picture are required", l.Code, m.ID)
			}
			for _, x := range m.Lessons {
				if !both(x.Title) {
					t.Errorf("%s.%s: a lesson without title", l.Code, m.ID)
				}
			}
			if m.ID != "judo" && len(m.Sentences) < 5 {
				t.Errorf("%s.%s: only %d sentences", l.Code, m.ID, len(m.Sentences))
			}
			if len(m.Guides) == 0 {
				t.Errorf("%s.%s: no notes", l.Code, m.ID)
			}
			for _, g := range m.Guides {
				if (l.Code != English && (!both(g.Title) || !both(g.Body))) || g.Body.Pt == "" {
					t.Errorf("%s.%s: the note %q misses a language", l.Code, m.ID, g.Title.En)
				}
			}
		}
		expected := want
		if l.Code == Japanese {
			expected = append(slices.Clone(want), "judo")
		}
		if !slices.Equal(got, expected) {
			t.Errorf("%s: modules %v", l.Code, got)
		}
	}
}

func TestEntries(t *testing.T) {
	c := loaded(t)
	kana := regexp.MustCompile(`^[ぁ-ゖァ-ヺー…]+$`)
	romaji := regexp.MustCompile(`^[a-zA-Zāīūēō' ,…-]+$`)
	for _, l := range c.Languages {
		for _, e := range c.LanguageEntries(l) {
			if e.Question != nil {
				q := e.Question
				if !both(q.Ask) || !both(q.Right) || !both(q.Why) {
					t.Errorf("%s misses a language", e.ID)
				}
				for _, w := range q.Wrong {
					if !both(w) || w == q.Right {
						t.Errorf("%s: bad option %v", e.ID, w)
					}
				}
				continue
			}
			if !both(e.Meaning) || e.Word == "" || e.Kind == "" {
				t.Errorf("%s is incomplete", e.ID)
			}
			if e.Note != nil && (e.Note.Pt == "" || (l.Code != English && e.Note.En == "")) {
				t.Errorf("%s: the note misses a language", e.ID)
			}
			if l.Code != Japanese {
				if e.IPA == "" || (l.Code == Latin && e.Church == "") {
					t.Errorf("%s has no transcription", e.ID)
				}
				if l.Code == French && e.Kind == "noun" && e.Gender == "" && !strings.Contains(e.Grammar, "f.") && !strings.Contains(e.Grammar, "m.") {
					t.Errorf("%s has no gender", e.ID)
				}
				continue
			}
			if Surface(e.Ruby) != e.Word || Reading(e.Ruby) != e.Kana {
				t.Errorf("%s: the reading does not match the word", e.ID)
			}
			if !kana.MatchString(e.Kana) || !romaji.MatchString(e.Romaji) {
				t.Errorf("%s: reading %q, rōmaji %q", e.ID, e.Kana, e.Romaji)
			}
			if e.Pitch != nil && *e.Pitch > len([]rune(e.Kana)) {
				t.Errorf("%s: the pitch falls after the word", e.ID)
			}
		}
	}
}

func TestSentences(t *testing.T) {
	c := loaded(t)
	for _, l := range c.Languages {
		for _, m := range l.Modules {
			for _, s := range m.Sentences {
				if !both(s.Meaning) || len(s.Uses) == 0 {
					t.Errorf("%s is incomplete", s.ID)
				}
				for _, id := range s.Uses {
					if c.Entry(id) == nil {
						t.Errorf("%s uses the unknown %s", s.ID, id)
					}
				}
				glue := " "
				if l.Code == Japanese {
					glue = ""
				}
				var words []string
				for _, x := range s.Tokens {
					words = append(words, x.Text)
				}
				if strings.Join(words, glue) != s.Text {
					t.Errorf("%s: the words %q do not make %q", s.ID, words, s.Text)
				}
			}
		}
	}
}

func TestBelts(t *testing.T) {
	c := loaded(t)
	belts := c.Language(Japanese).Belts
	if len(belts) != 10 {
		t.Fatalf("%d belts", len(belts))
	}
	throws, holds := map[int]int{}, 0
	for _, e := range c.ModuleEntries(c.Module(Japanese, "judo")) {
		throws[e.Kyo]++
		if e.Group == "osaekomi" {
			holds++
		}
	}
	for i, b := range belts {
		if i > 0 && b.Grade != belts[i-1].Grade-1 {
			t.Errorf("%s: kyu %d after %d", b.ID, b.Grade, belts[i-1].Grade)
		}
		if !both(b.Name) || len(b.Colors) == 0 || len(b.Program) == 0 {
			t.Errorf("%s is incomplete", b.ID)
		}
		if throws[b.Kyo] < b.Throws || holds < b.Holds {
			t.Errorf("%s asks for %d throws of %d and %d holds of %d", b.ID, b.Throws, throws[b.Kyo], b.Holds, holds)
		}
		for _, id := range append(slices.Clone(b.Enter), b.Series...) {
			if c.Entry(id) == nil {
				t.Errorf("%s asks for the unknown %s", b.ID, id)
			}
		}
	}
	for _, kyo := range []int{1, 2, 3, 4} {
		if throws[kyo] == 0 {
			t.Errorf("no throws in kyo %d", kyo)
		}
	}
}

func TestSame(t *testing.T) {
	c := loaded(t)
	var words []string
	for _, e := range c.Same(c.Entry("la.body.head")) {
		words = append(words, e.Word)
	}
	if !slices.Equal(words, []string{"head", "頭", "la tête"}) {
		t.Error(words)
	}
}

func TestRuby(t *testing.T) {
	r := ParseRuby("お{母:かあ}さん")
	if Surface(r) != "お母さん" || Reading(r) != "おかあさん" {
		t.Error(r)
	}
}

func TestRomaji(t *testing.T) {
	for kana, want := range map[string]string{
		"とうきょう": "tōkyō", "がっこう": "gakkō", "しんぶん": "shinbun", "ちゃ": "cha", "コーヒー": "kōhī",
		"まっちゃ": "matcha", "きんえん": "kin'en", "じゅうどう": "jūdō", "おかあさん": "okāsan", "おにいさん": "oniisan",
	} {
		if got := Romaji(kana); got != want {
			t.Errorf("%s: %s, want %s", kana, got, want)
		}
	}
	for _, kana := range []string{"たべる", "じゅうどう", "きって", "ひゃく"} {
		if got := Hiragana(Spell(kana)); got != "" && got != kana && Spell(got) != Spell(kana) {
			t.Errorf("%s spelled as %s is read as %s", kana, Spell(kana), got)
		}
	}
}
