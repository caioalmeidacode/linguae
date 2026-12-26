package session

import "linguae/internal/course"

const (
	Read    = "read"
	Listen  = "listen"
	Write   = "write"
	Grammar = "grammar"
	Theory  = "theory"
)

var skills = map[string]string{
	"meaning": Read, "reading": Read, "picture": Read, "sense": Read, "digits": Read,
	"listen": Listen, "hear": Listen, "dictation": Listen, "hearbuild": Listen, "hearnumber": Listen,
	"word": Write, "kanji": Write, "type": Write, "build": Write, "saynumber": Write,
	"gender": Grammar, "form": Grammar, "gap": Grammar, "sum": Grammar,
	"question": Theory, "group": Theory, "kyo": Theory, "series": Theory,
}

type Exercise struct {
	N        int      `json:"n"`
	Type     string   `json:"type"`
	Mode     string   `json:"mode"`
	Ask      string   `json:"ask"`
	Prompt   Prompt   `json:"prompt"`
	Options  []Option `json:"options,omitempty"`
	Pairs    []Pair   `json:"pairs,omitempty"`
	Keys     []string `json:"keys,omitempty"`
	Entry    string   `json:"entry,omitempty"`
	Sentence string   `json:"sentence,omitempty"`
	Again    bool     `json:"again,omitempty"`

	right  int
	order  []string
	number int
	words  []string
	text   string
	kana   string
	why    string
	tries  int
	remake func() *Exercise
}

type Prompt struct {
	Text    string         `json:"text,omitempty"`
	Tokens  []course.Token `json:"tokens,omitempty"`
	Ruby    []course.Ruby  `json:"ruby,omitempty"`
	Kana    string         `json:"kana,omitempty"`
	Romaji  string         `json:"romaji,omitempty"`
	Gloss   string         `json:"gloss,omitempty"`
	Audio   []string       `json:"audio,omitempty"`
	Hidden  bool           `json:"hidden,omitempty"`
	Picture string         `json:"picture,omitempty"`
	Colors  []string       `json:"colors,omitempty"`
	Sign    string         `json:"sign,omitempty"`
	Gap     *int           `json:"gap,omitempty"`
}

type Option struct {
	Entry   string        `json:"entry,omitempty"`
	Text    string        `json:"text,omitempty"`
	Ruby    []course.Ruby `json:"ruby,omitempty"`
	Kana    string        `json:"kana,omitempty"`
	Romaji  string        `json:"romaji,omitempty"`
	Picture string        `json:"picture,omitempty"`
	Colors  []string      `json:"colors,omitempty"`
	Sign    string        `json:"sign,omitempty"`
}

type Pair struct {
	Entry string   `json:"entry"`
	Audio []string `json:"audio,omitempty"`
	Word  Option   `json:"word"`
	Match Option   `json:"match"`
}
