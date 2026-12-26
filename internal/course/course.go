package course

import (
	"embed"
	"fmt"
	"sync"

	"linguae/internal/grammar"
)

//go:embed content
var content embed.FS

const (
	Latin    = "la"
	English  = "en"
	Japanese = "ja"
	French   = "fr"
)

var Codes = []string{Latin, English, Japanese, French}

type Text struct {
	En string `json:"en,omitempty"`
	Pt string `json:"pt,omitempty"`
}

func (t Text) Empty() bool { return t.En == "" && t.Pt == "" }

func (t Text) orNil() *Text {
	if t.Empty() {
		return nil
	}
	return &t
}

type Language struct {
	Code    string    `json:"code"`
	Name    string    `json:"name"`
	Native  string    `json:"native"`
	Modules []*Module `json:"modules"`
	Belts   []*Belt   `json:"belts,omitempty"`
}

type Module struct {
	ID        string      `json:"id"`
	Title     Text        `json:"title"`
	About     Text        `json:"about"`
	Picture   string      `json:"picture"`
	Lessons   []*Lesson   `json:"lessons"`
	Sentences []*Sentence `json:"sentences"`
	Guides    []*Guide    `json:"guides"`
}

type Lesson struct {
	Title   Text     `json:"title"`
	About   *Text    `json:"about,omitempty"`
	Section *Text    `json:"section,omitempty"`
	Items   []string `json:"items"`
}

type Guide struct {
	Title Text `json:"title"`
	Body  Text `json:"body"`
}

type Entry struct {
	ID       string         `json:"id"`
	Lang     string         `json:"lang"`
	Module   string         `json:"module"`
	Key      string         `json:"key"`
	Kind     string         `json:"kind"`
	Word     string         `json:"word"`
	Ruby     []Ruby         `json:"ruby,omitempty"`
	Kana     string         `json:"kana,omitempty"`
	Romaji   string         `json:"romaji,omitempty"`
	Pitch    *int           `json:"pitch,omitempty"`
	Forms    []string       `json:"forms,omitempty"`
	Grammar  string         `json:"grammar,omitempty"`
	Gender   string         `json:"gender,omitempty"`
	IPA      string         `json:"ipa,omitempty"`
	Church   string         `json:"church,omitempty"`
	Meaning  Text           `json:"meaning"`
	Note     *Text          `json:"note,omitempty"`
	Accept   []string       `json:"accept,omitempty"`
	Picture  string         `json:"picture,omitempty"`
	Colors   []string       `json:"colors,omitempty"`
	Sign     string         `json:"sign,omitempty"`
	Class    string         `json:"class,omitempty"`
	Group    string         `json:"group,omitempty"`
	Kyo      int            `json:"kyo,omitempty"`
	Video    string         `json:"video,omitempty"`
	Kodokan  bool           `json:"kodokan,omitempty"`
	Question *Question      `json:"question,omitempty"`
	Table    *grammar.Table `json:"table,omitempty"`
}

type Question struct {
	Ask   Text   `json:"ask"`
	Right Text   `json:"right"`
	Wrong []Text `json:"wrong"`
	Why   Text   `json:"why"`
}

type Sentence struct {
	ID      string   `json:"id"`
	Lang    string   `json:"lang"`
	Module  string   `json:"module"`
	Text    string   `json:"text"`
	Tokens  []Token  `json:"tokens"`
	Romaji  string   `json:"romaji,omitempty"`
	Meaning Text     `json:"meaning"`
	Note    *Text    `json:"note,omitempty"`
	Uses    []string `json:"uses"`
}

type Token struct {
	Text string `json:"text"`
	Ruby []Ruby `json:"ruby,omitempty"`
}

type Belt struct {
	ID      string   `json:"id"`
	Name    Text     `json:"name"`
	Grade   int      `json:"grade"`
	Colors  []string `json:"colors"`
	Kyo     int      `json:"kyo"`
	Throws  int      `json:"throws"`
	Holds   int      `json:"holds"`
	Enter   []string `json:"enter"`
	Groups  int      `json:"groups,omitempty"`
	Kyos    int      `json:"kyos,omitempty"`
	Ground  bool     `json:"ground,omitempty"`
	Series  []string `json:"series,omitempty"`
	Program []Text   `json:"program"`
	Extra   []Text   `json:"extra,omitempty"`
}

type Course struct {
	Languages []*Language
	entries   map[string]*Entry
	sentences map[string]*Sentence
	modules   map[string]*Module
}

var names = map[string][2]string{
	Latin:    {"Latin", "Lingua Latīna"},
	English:  {"English", "English"},
	Japanese: {"Japanese", "日本語"},
	French:   {"French", "Français"},
}

var load = sync.OnceValues(func() (*Course, error) { return parse(content) })

func Load() (*Course, error) { return load() }

func (c *Course) Language(code string) *Language {
	for _, l := range c.Languages {
		if l.Code == code {
			return l
		}
	}
	return nil
}

func (c *Course) Module(lang, id string) *Module { return c.modules[lang+"."+id] }

func (c *Course) Entry(id string) *Entry { return c.entries[id] }

func (c *Course) Sentence(id string) *Sentence { return c.sentences[id] }

func (c *Course) Entries(ids []string) []*Entry {
	out := make([]*Entry, 0, len(ids))
	for _, id := range ids {
		if e := c.entries[id]; e != nil {
			out = append(out, e)
		}
	}
	return out
}

func (c *Course) ModuleEntries(m *Module) []*Entry {
	seen := map[string]bool{}
	var out []*Entry
	for _, l := range m.Lessons {
		for _, e := range c.Entries(l.Items) {
			if !seen[e.ID] {
				seen[e.ID] = true
				out = append(out, e)
			}
		}
	}
	return out
}

func (c *Course) LanguageEntries(l *Language) []*Entry {
	seen := map[string]bool{}
	var out []*Entry
	for _, m := range l.Modules {
		for _, e := range c.ModuleEntries(m) {
			if !seen[e.ID] {
				seen[e.ID] = true
				out = append(out, e)
			}
		}
	}
	return out
}

func (c *Course) Belt(id string) *Belt {
	for _, b := range c.Language(Japanese).Belts {
		if b.ID == id {
			return b
		}
	}
	return nil
}

func (c *Course) Same(e *Entry) []*Entry {
	var out []*Entry
	for _, code := range Codes {
		if code == e.Lang {
			continue
		}
		if o := c.entries[code+"."+e.Module+"."+e.Key]; o != nil {
			out = append(out, o)
		}
	}
	return out
}

func fail(file string, line int, format string, args ...any) error {
	return fmt.Errorf("%s:%d: %s", file, line, fmt.Sprintf(format, args...))
}
