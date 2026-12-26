package session

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"linguae/internal/course"
	"linguae/internal/memory"
)

type allVoices struct{}

func (allVoices) Find(id string) string { return "voice/" + id }
func (allVoices) Number(lang string, n int) string {
	return "voice/" + lang + "/numbers." + strconv.Itoa(n) + ".ogg"
}

type noVoices struct{}

func (noVoices) Find(string) string        { return "" }
func (noVoices) Number(string, int) string { return "" }

type notes struct {
	cards map[string]memory.Card
	tests []Test
}

func newNotes() *notes { return &notes{cards: map[string]memory.Card{}} }

func (n *notes) Card(id string) memory.Card { return n.cards[id] }
func (n *notes) Review(id string, r memory.Rating, day int) {
	n.cards[id] = n.cards[id].Review(r, day)
}
func (n *notes) SaveTest(t Test) { n.tests = append(n.tests, t) }

var start = time.Date(2026, 12, 25, 18, 0, 0, 0, time.Local)

func load(t testing.TB) *course.Course {
	t.Helper()
	c, err := course.Load()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func rightAnswer(t *testing.T, x *Exercise, c *course.Course) Given {
	g := Given{N: x.N}
	switch x.Mode {
	case "choose":
		g.Choice = &x.right
	case "type":
		if x.Type == "saynumber" {
			g.Text = x.text
		} else {
			g.Text = c.Entry(x.Entry).Word
		}
	case "digits":
		g.Text = x.text
	case "tiles":
		used := map[int]bool{}
		for _, w := range x.order {
			at := -1
			for i, o := range x.Options {
				if o.Text == w && !used[i] {
					at = i
					break
				}
			}
			if at < 0 {
				t.Fatalf("%s: no tile for %q", x.Sentence, w)
			}
			used[at] = true
			g.Order = append(g.Order, at)
		}
	}
	return g
}

func inspect(t *testing.T, x *Exercise) {
	t.Helper()
	where := x.Type + " " + x.Entry + x.Sentence
	switch x.Mode {
	case "card", "type", "digits", "tiles":
	case "pairs":
		if len(x.Pairs) < 4 {
			t.Errorf("%s: %d pairs", where, len(x.Pairs))
		}
	case "choose":
		if len(x.Options) < 2 || x.right >= len(x.Options) {
			t.Fatalf("%s: %d options, right %d", where, len(x.Options), x.right)
		}
		seen := map[string]bool{}
		for _, o := range x.Options {
			k := o.Text + "|" + o.Picture + "|" + o.Sign
			if seen[k] || k == "||" {
				t.Errorf("%s: repeated or empty option %q", where, k)
			}
			seen[k] = true
		}
	default:
		t.Fatalf("%s: mode %q", where, x.Mode)
	}
	if x.Mode != "card" && x.Ask == "" {
		t.Errorf("%s: no instruction", where)
	}
	if x.Mode != "card" && x.Mode != "pairs" && skills[x.Type] == "" {
		t.Errorf("%s: no skill", where)
	}
	if x.Type == "type" && x.Prompt.Text == "" && x.Prompt.Sign == "" {
		t.Errorf("%s: empty prompt", where)
	}
}

func play(t *testing.T, s *Session, c *course.Course, mistakes float64, r *rand.Rand) *Summary {
	t.Helper()
	for range 400 {
		x := s.State().Exercise
		if x == nil {
			t.Fatal("no exercise and no summary")
		}
		inspect(t, x)
		g := rightAnswer(t, x, c)
		if x.Mode != "card" && r.Float64() < mistakes {
			g = Given{N: x.N, Skip: true}
			if x.Mode == "pairs" {
				g = Given{N: x.N, Missed: []string{x.words[0]}}
			}
		}
		res, err := s.Answer(g)
		if err != nil {
			t.Fatal(err)
		}
		if x.Mode != "pairs" && !s.quiet() && !g.Skip && !res.Right {
			t.Fatalf("%s %s: the right answer %+v was refused", x.Type, x.Entry+x.Sentence, g)
		}
		if res.Summary != nil {
			return res.Summary
		}
	}
	t.Fatal("the session does not end")
	return nil
}

func TestEveryLesson(t *testing.T) {
	c := load(t)
	r := rand.New(rand.NewPCG(1, 2))
	for _, voices := range []Voices{allVoices{}, noVoices{}} {
		for _, l := range c.Languages {
			n := newNotes()
			for _, m := range l.Modules {
				for i, lesson := range m.Lessons {
					req := Request{Lang: l.Code, Mode: "lesson", Module: m.ID, Lesson: i}
					for {
						s, err := Start(c, req, i%2 == 0, voices, n, start, r)
						if err != nil {
							t.Fatalf("%s %s %d: %v", l.Code, m.ID, i, err)
						}
						play(t, s, c, 0.15, r)
						if !slices.ContainsFunc(lesson.Items, func(id string) bool { return !n.Card(id).Known() }) {
							break
						}
					}
				}
			}
			for _, e := range c.LanguageEntries(l) {
				if !n.Card(e.ID).Known() {
					t.Errorf("%s was never learned", e.ID)
				}
			}
		}
	}
}

func learnAll(c *course.Course, l *course.Language, n *notes, day int) {
	for _, e := range c.LanguageEntries(l) {
		n.Review(e.ID, memory.Good, day)
	}
}

func TestEveryOtherMode(t *testing.T) {
	c := load(t)
	r := rand.New(rand.NewPCG(3, 4))
	for _, l := range c.Languages {
		n := newNotes()
		learnAll(c, l, n, memory.Day(start)-30)
		var requests []Request
		for _, m := range l.Modules {
			for _, mode := range []string{"review", "practice", "test"} {
				requests = append(requests, Request{Lang: l.Code, Mode: mode, Module: m.ID})
			}
		}
		requests = append(requests, Request{Lang: l.Code, Mode: "exam"}, Request{Lang: l.Code, Mode: "review"}, Request{Lang: l.Code, Mode: "practice"})
		for _, b := range l.Belts {
			for range 5 {
				requests = append(requests, Request{Lang: l.Code, Mode: "belt", Belt: b.ID})
			}
		}
		for _, what := range []string{"read", "write", "listen", "sums"} {
			for _, top := range []int{20, 100, 1000, 10000} {
				requests = append(requests, Request{Lang: l.Code, Mode: "drill", Drill: Drill{what, top}})
			}
		}
		for i, req := range requests {
			s, err := Start(c, req, i%2 == 0, allVoices{}, n, start, r)
			if err != nil {
				t.Fatalf("%+v: %v", req, err)
			}
			sum := play(t, s, c, 0.2, r)
			if sum.Total == 0 {
				t.Errorf("%+v: nothing was asked", req)
			}
			switch req.Mode {
			case "exam":
				if sum.Total < 35 || sum.Total > examSize {
					t.Errorf("%s exam with %d questions", l.Code, sum.Total)
				}
			case "belt":
				if sum.Total != beltSize {
					t.Errorf("belt %s with %d questions", req.Belt, sum.Total)
				}
			}
		}
	}
}

func TestLessonTeachesAndSchedules(t *testing.T) {
	c := load(t)
	n := newNotes()
	r := rand.New(rand.NewPCG(5, 6))
	s, err := Start(c, Request{Lang: "ja", Mode: "lesson", Module: "body"}, true, allVoices{}, n, start, r)
	if err != nil {
		t.Fatal(err)
	}
	sum := play(t, s, c, 0, r)
	if len(sum.Words) != 7 || sum.Right != sum.Total {
		t.Fatalf("summary %+v", sum)
	}
	for _, w := range sum.Words {
		if w.Days != 2 || !w.Clean {
			t.Errorf("%s comes back in %d days", w.Entry, w.Days)
		}
	}
}

func TestMistakesComeBack(t *testing.T) {
	c := load(t)
	n := newNotes()
	r := rand.New(rand.NewPCG(7, 8))
	learnAll(c, c.Language("fr"), n, memory.Day(start)-10)
	s, _ := Start(c, Request{Lang: "fr", Mode: "review", Module: "food"}, true, allVoices{}, n, start, r)
	x := s.State().Exercise
	total := s.State().Total
	res, _ := s.Answer(Given{N: x.N, Skip: true})
	if res.Right || res.Total != total || res.Done != 0 {
		t.Fatalf("after a mistake: %+v", res)
	}
	if n.Card(x.Entry).Lapses != 1 {
		t.Error("the mistake was not recorded")
	}
	again := 0
	for _, q := range s.queue {
		if q.Again && q.Entry == x.Entry {
			again++
		}
	}
	if again != 1 {
		t.Errorf("the word comes back %d times", again)
	}
	if _, err := s.Answer(Given{N: x.N}); err == nil {
		t.Error("the same question was answered twice")
	}
}

func TestTestsAreQuietAndPlace(t *testing.T) {
	c := load(t)
	n := newNotes()
	r := rand.New(rand.NewPCG(9, 10))
	s, _ := Start(c, Request{Lang: "la", Mode: "test", Module: "colors"}, false, allVoices{}, n, start, r)
	res, _ := s.Answer(rightAnswer(t, s.State().Exercise, c))
	if !res.Quiet || res.Right || res.Answer != nil {
		t.Errorf("the test gives the result away: %+v", res)
	}
	play(t, s, c, 0, r)
	if len(n.tests) != 1 || n.tests[0].Right != n.tests[0].Total || n.tests[0].Scope != "colors" {
		t.Fatalf("saved tests %+v", n.tests)
	}
	placed := 0
	for _, card := range n.cards {
		if card.Known() && card.Due-memory.Day(start) > 5 {
			placed++
		}
	}
	if placed < 10 {
		t.Errorf("only %d words were placed as known", placed)
	}
}

func TestLatinOrderIsFree(t *testing.T) {
	x := &Exercise{Sentence: "la.food.s1", text: "Piscis in aquā est.", order: strings.Fields("piscis in aquā est")}
	cases := []struct {
		given string
		right bool
	}{
		{"piscis in aquā est", true}, {"piscis est in aquā", true}, {"in aquā piscis est", true},
		{"piscis aquā in est", false}, {"piscis in est aquā", false}, {"piscis in aquā", false},
	}
	for _, c := range cases {
		if right, _ := x.acceptsOrder("la", strings.Fields(c.given)); right != c.right {
			t.Errorf("%q: %v", c.given, right)
		}
	}
	if right, _ := x.acceptsOrder("fr", strings.Fields("piscis est in aquā")); right {
		t.Error("only latin moves its words")
	}
}
