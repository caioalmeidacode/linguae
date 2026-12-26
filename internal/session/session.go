package session

import (
	"errors"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"linguae/internal/course"
	"linguae/internal/memory"
)

type Progress interface {
	Card(id string) memory.Card
	Review(id string, r memory.Rating, day int)
	SaveTest(t Test)
}

type Test struct {
	ID      string            `json:"id"`
	At      time.Time         `json:"at"`
	Lang    string            `json:"lang"`
	Mode    string            `json:"mode"`
	Scope   string            `json:"scope"`
	Right   int               `json:"right"`
	Total   int               `json:"total"`
	Skills  map[string][2]int `json:"skills"`
	Mistake []string          `json:"mistakes"`
}

type Given struct {
	N      int      `json:"n"`
	Choice *int     `json:"choice"`
	Text   string   `json:"text"`
	Order  []int    `json:"order"`
	Missed []string `json:"missed"`
	Skip   bool     `json:"skip"`
}

type Result struct {
	Quiet   bool      `json:"quiet,omitempty"`
	Right   bool      `json:"right"`
	Slip    string    `json:"slip,omitempty"`
	Choice  int       `json:"choice"`
	Answer  *Answer   `json:"answer,omitempty"`
	Done    int       `json:"done"`
	Total   int       `json:"total"`
	Next    *Exercise `json:"next,omitempty"`
	Summary *Summary  `json:"summary,omitempty"`
}

type Answer struct {
	Text     string   `json:"text"`
	Kana     string   `json:"kana,omitempty"`
	Romaji   string   `json:"romaji,omitempty"`
	Gloss    string   `json:"gloss,omitempty"`
	Why      string   `json:"why,omitempty"`
	Entry    string   `json:"entry,omitempty"`
	Sentence string   `json:"sentence,omitempty"`
	Audio    []string `json:"audio,omitempty"`
}

type Mistake struct {
	Exercise *Exercise `json:"exercise"`
	Given    string    `json:"given"`
	Answer   *Answer   `json:"answer"`
}

type Word struct {
	Entry string `json:"entry"`
	Days  int    `json:"days"`
	Clean bool   `json:"clean"`
}

type Summary struct {
	Mode     string            `json:"mode"`
	Right    int               `json:"right"`
	Total    int               `json:"total"`
	Seconds  int               `json:"seconds"`
	Skills   map[string][2]int `json:"skills"`
	Words    []Word            `json:"words,omitempty"`
	Mistakes []Mistake         `json:"mistakes,omitempty"`
}

type State struct {
	Request  Request   `json:"request"`
	Done     int       `json:"done"`
	Total    int       `json:"total"`
	Exercise *Exercise `json:"exercise"`
}

type Session struct {
	request  Request
	builder  *builder
	progress Progress
	known    vocabularyCache
	day      int
	started  time.Time
	queue    []*Exercise
	count    int
	done     int
	right    int
	asked    int
	skills   map[string][2]int
	missed   map[string]int
	slips    map[string]bool
	rated    map[string]bool
	order    []string
	mistakes []Mistake
	passed   map[string]bool
}

type vocabularyCache map[string]vocabulary

func Start(c *course.Course, req Request, portuguese bool, voices Voices, p Progress, now time.Time, r *rand.Rand) (*Session, error) {
	lang := c.Language(req.Lang)
	if lang == nil {
		return nil, errors.New("unknown language")
	}
	b := &builder{course: c, lang: lang, portuguese: portuguese || req.Lang == course.English, voices: voices, rand: r, pools: map[string][]*course.Entry{}}
	s := &Session{
		request: req, builder: b, progress: p, known: vocabularyCache{}, day: memory.Day(now), started: now,
		skills: map[string][2]int{}, missed: map[string]int{}, slips: map[string]bool{}, rated: map[string]bool{}, passed: map[string]bool{},
	}
	scope := c.LanguageEntries(lang)
	var m *course.Module
	if req.Module != "" {
		if m = c.Module(req.Lang, req.Module); m == nil {
			return nil, errUnknown
		}
		scope = c.ModuleEntries(m)
	}
	isKnown := func(id string) bool { return p.Card(id).Known() }
	switch req.Mode {
	case "lesson":
		if m == nil {
			return nil, errUnknown
		}
		list, err := b.lesson(m, req.Lesson, isKnown)
		if err != nil {
			return nil, err
		}
		s.queue = list
	case "review":
		s.queue = b.review(due(scope, p.Card, s.day), p.Card, reviewSize)
	case "practice":
		s.queue = b.practice(weakest(scope, p.Card, s.day), p.Card)
	case "test":
		if m == nil {
			return nil, errUnknown
		}
		s.queue = b.prove(scope, []*course.Module{m}, min(testSize, len(scope)))
	case "exam":
		s.queue = b.exam(lang)
	case "belt":
		belt := c.Belt(req.Belt)
		if belt == nil || req.Lang != course.Japanese {
			return nil, errUnknown
		}
		s.queue = b.belt(belt)
	case "drill":
		s.queue = b.drill(req.Drill)
	default:
		return nil, errors.New("unknown mode")
	}
	if len(s.queue) == 0 {
		return nil, errEmpty
	}
	for _, x := range s.queue {
		s.number(x)
	}
	return s, nil
}

func (s *Session) number(x *Exercise) {
	s.count++
	x.N = s.count
}

func (s *Session) quiet() bool {
	return s.request.Mode == "test" || s.request.Mode == "exam" || s.request.Mode == "belt"
}

func (s *Session) total() int { return s.done + len(s.queue) }

func (s *Session) State() State {
	st := State{Request: s.request, Done: s.done, Total: s.total()}
	if len(s.queue) > 0 {
		st.Exercise = s.queue[0]
	}
	return st
}

func (s *Session) vocabulary(module string) vocabulary {
	if s.quiet() {
		return nil
	}
	v, ok := s.known[module]
	if !ok {
		v = newVocabulary(s.builder.pool(module))
		s.known[module] = v
	}
	return v
}

func (s *Session) grade(x *Exercise, g Given) (verdict, string) {
	switch x.Mode {
	case "card":
		return verdict{right: true}, ""
	case "choose":
		if g.Choice == nil || *g.Choice < 0 || *g.Choice >= len(x.Options) {
			return verdict{}, ""
		}
		o := x.Options[*g.Choice]
		text := o.Text
		if text == "" {
			text = o.Sign
		}
		return verdict{right: *g.Choice == x.right}, text
	case "type":
		if x.Type == "saynumber" {
			return checkNumber(s.request.Lang, x, g.Text), g.Text
		}
		e := s.builder.course.Entry(x.Entry)
		v := check(e, g.Text, s.vocabulary(e.Module))
		if !v.right && x.Type == "dictation" {
			for _, o := range s.builder.pool(e.Module) {
				if o.ID != e.ID && sound(o) == sound(e) && check(o, g.Text, nil).right {
					return verdict{right: true}, g.Text
				}
			}
		}
		return v, g.Text
	case "digits":
		return checkDigits(x, g.Text), g.Text
	case "tiles":
		var words []string
		for _, i := range g.Order {
			if i >= 0 && i < len(x.Options) {
				words = append(words, x.Options[i].Text)
			}
		}
		space := " "
		if s.request.Lang == course.Japanese {
			space = ""
		}
		right, usual := x.acceptsOrder(s.request.Lang, words)
		v := verdict{right: right}
		if right && !usual {
			v.slip = slipOrder
		}
		return v, strings.Join(words, space)
	case "pairs":
		return verdict{right: len(g.Missed) == 0}, ""
	}
	return verdict{}, ""
}

func (s *Session) answer(x *Exercise) *Answer {
	b := s.builder
	a := &Answer{Entry: x.Entry, Sentence: x.Sentence, Why: x.why}
	if x.Mode == "choose" {
		o := x.Options[x.right]
		a.Text, a.Kana, a.Romaji = o.Text, o.Kana, o.Romaji
		if a.Text == "" {
			a.Text = o.Sign
		}
	}
	if q := b.course.Sentence(x.Sentence); q != nil {
		a.Romaji, a.Gloss, a.Audio = q.Romaji, b.gloss(q.Meaning), b.voice(q.ID)
		if x.Mode == "tiles" || x.Type == "gap" {
			a.Text = q.Text
		}
		return a
	}
	if e := b.course.Entry(x.Entry); e != nil && e.Question == nil {
		a.Audio = b.voice(e.ID)
		if x.Type != "form" && x.Type != "gender" && x.Type != "group" && x.Type != "kyo" && x.Type != "series" {
			a.Text, a.Kana, a.Romaji = e.Word, e.Kana, e.Romaji
		}
		a.Gloss = b.gloss(e.Meaning)
		return a
	}
	if x.Mode == "digits" || x.Type == "saynumber" {
		a.Text, a.Kana = x.text, x.kana
		if x.Type == "saynumber" {
			if x.kana != "" {
				a.Romaji = course.Romaji(x.kana)
			}
			a.Audio = b.numberVoice(x.number)
		}
	}
	return a
}

func (s *Session) Answer(g Given) (*Result, error) {
	if len(s.queue) == 0 {
		return nil, errors.New("the session is over")
	}
	x := s.queue[0]
	if g.N != x.N {
		return nil, errors.New("this question was already answered")
	}
	s.queue = s.queue[1:]
	v, given := verdict{}, ""
	if !g.Skip {
		v, given = s.grade(x, g)
	}
	s.record(x, g, v, given)
	r := &Result{Right: v.right, Slip: v.slip, Choice: x.right, Done: s.done, Total: s.total(), Quiet: s.quiet()}
	if x.Mode != "card" && x.Mode != "pairs" && !s.quiet() {
		r.Answer = s.answer(x)
	}
	if len(s.queue) == 0 {
		r.Summary = s.finish()
	} else {
		r.Next = s.queue[0]
	}
	if r.Quiet {
		r.Right, r.Slip, r.Choice = false, "", 0
	}
	return r, nil
}

func (s *Session) record(x *Exercise, g Given, v verdict, given string) {
	if x.Mode == "card" {
		s.done++
		s.note(x.Entry)
		return
	}
	if !x.Again && x.Mode != "pairs" {
		s.asked++
		t := s.skills[skills[x.Type]]
		t[1]++
		if v.right {
			s.right++
			t[0]++
		}
		s.skills[skills[x.Type]] = t
	}
	entries := []string{x.Entry}
	if x.Mode == "pairs" {
		entries = x.words
	}
	for _, id := range entries {
		if id == "" {
			continue
		}
		s.note(id)
		if x.Mode == "pairs" && !slices.Contains(g.Missed, id) {
			continue
		}
		if !v.right {
			s.missed[id]++
		} else if v.slip != "" && v.slip != slipOrder {
			s.slips[id] = true
		}
		if s.quiet() && v.right {
			s.passed[id] = true
		}
	}
	if !v.right && x.Mode != "pairs" && !x.Again {
		s.mistakes = append(s.mistakes, Mistake{Exercise: x, Given: given, Answer: s.answer(x)})
	}
	if again := s.again(x, v); again != nil {
		s.number(again)
		s.queue = slices.Insert(s.queue, min(3, len(s.queue)), again)
	} else {
		s.done++
	}
	if !s.quiet() && s.request.Mode != "drill" {
		s.rate()
	}
}

func (s *Session) again(x *Exercise, v verdict) *Exercise {
	if v.right || s.quiet() || x.remake == nil || x.tries == maxTries {
		return nil
	}
	again := x.remake()
	if again != nil {
		again.Again, again.tries, again.remake = true, x.tries+1, x.remake
	}
	return again
}

func (s *Session) note(id string) {
	if id != "" && !slices.Contains(s.order, id) {
		s.order = append(s.order, id)
	}
}

func (s *Session) rate() {
	waiting := map[string]bool{}
	for _, x := range s.queue {
		waiting[x.Entry] = true
		for _, id := range x.words {
			waiting[id] = true
		}
	}
	for _, id := range s.order {
		if s.rated[id] || (waiting[id] && (s.request.Mode == "lesson" || s.missed[id] == 0)) {
			continue
		}
		s.rated[id] = true
		s.progress.Review(id, s.rating(id), s.day)
	}
}

func (s *Session) rating(id string) memory.Rating {
	known := s.progress.Card(id).Known()
	switch {
	case s.missed[id] == 0 && !s.slips[id]:
		return memory.Good
	case s.missed[id] == 0, s.missed[id] == 1 && !known:
		return memory.Hard
	}
	return memory.Again
}

func (s *Session) finish() *Summary {
	out := &Summary{Mode: s.request.Mode, Right: s.right, Total: s.asked, Skills: s.skills, Mistakes: s.mistakes,
		Seconds: int(time.Since(s.started).Seconds())}
	if s.quiet() {
		s.finishTest()
	}
	if s.request.Mode == "drill" {
		return out
	}
	for _, id := range s.order {
		c := s.progress.Card(id)
		if c.Known() {
			out.Words = append(out.Words, Word{Entry: id, Days: c.Due - s.day, Clean: s.missed[id] == 0})
		}
	}
	return out
}

func (s *Session) finishTest() {
	var wrong []string
	for _, id := range s.order {
		known := s.progress.Card(id).Known()
		switch {
		case s.missed[id] > 0:
			wrong = append(wrong, id)
			if known {
				s.progress.Review(id, memory.Again, s.day)
			}
		case known:
			s.progress.Review(id, memory.Good, s.day)
		case s.passed[id]:
			s.progress.Review(id, memory.Easy, s.day)
		}
	}
	scope := s.request.Module
	if s.request.Mode == "belt" {
		scope = s.request.Belt
	}
	s.progress.SaveTest(Test{
		ID: strconv.FormatInt(s.started.UnixMilli(), 36), At: s.started, Lang: s.request.Lang, Mode: s.request.Mode, Scope: scope,
		Right: s.right, Total: s.asked, Skills: s.skills, Mistake: wrong,
	})
}
