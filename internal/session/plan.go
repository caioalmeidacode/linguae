package session

import (
	"errors"
	"slices"
	"sort"

	"linguae/internal/course"
	"linguae/internal/memory"
)

type Request struct {
	Lang   string `json:"lang"`
	Mode   string `json:"mode"`
	Module string `json:"module,omitempty"`
	Lesson int    `json:"lesson,omitempty"`
	Belt   string `json:"belt,omitempty"`
	Drill  Drill  `json:"drill"`
}

const (
	reviewSize   = 25
	practiceSize = 15
	testSize     = 20
	examSize     = 40
	maxTries     = 3
	beltSize     = 20
)

var (
	errUnknown = errors.New("this lesson does not exist")
	errEmpty   = errors.New("there is nothing to ask yet")
)

type maker func(*course.Entry) *Exercise

func (b *builder) first(e *course.Entry, makers ...maker) *Exercise {
	for _, m := range makers {
		if x := m(e); x != nil {
			if x.remake == nil {
				x.remake = func() *Exercise { return m(e) }
			}
			return x
		}
	}
	return nil
}

func (b *builder) recognize(e *course.Entry) *Exercise {
	if b.rand.IntN(3) == 0 {
		return b.first(e, b.question, b.picture, b.meaning)
	}
	return b.first(e, b.question, b.meaning)
}

func (b *builder) recall(e *course.Entry) *Exercise {
	switch b.rand.IntN(4) {
	case 0:
		return b.first(e, b.question, b.listen, b.word)
	case 1:
		return b.first(e, b.question, b.hear, b.word)
	case 2:
		if e.Lang == course.Japanese {
			return b.first(e, b.question, b.reading, b.kanji, b.word)
		}
	}
	return b.first(e, b.question, b.word)
}

func (b *builder) produce(e *course.Entry) *Exercise {
	if b.rand.IntN(4) == 0 {
		return b.first(e, b.question, b.dictation, b.phrase, b.typed, b.word)
	}
	return b.first(e, b.question, b.typed, b.phrase, b.word)
}

func (b *builder) detail(e *course.Entry) *Exercise {
	if e.Group != "" {
		if e.Kyo > 0 && b.rand.IntN(3) == 0 {
			return b.first(e, b.kyo)
		}
		return b.first(e, b.group)
	}
	if e.Table != nil && (e.Kind == "verb" || b.rand.IntN(2) == 0) {
		return b.first(e, b.form, b.gender)
	}
	return b.first(e, b.gender, b.form)
}

func (b *builder) sentence(s *course.Sentence, makers ...func(*course.Sentence) *Exercise) *Exercise {
	for _, m := range makers {
		if x := m(s); x != nil {
			x.remake = func() *Exercise { return m(s) }
			return x
		}
	}
	return nil
}

func add(list []*Exercise, more ...*Exercise) []*Exercise {
	for _, x := range more {
		if x != nil {
			list = append(list, x)
		}
	}
	return list
}

func (b *builder) lesson(m *course.Module, at int, known func(string) bool) ([]*Exercise, error) {
	if at < 0 || at >= len(m.Lessons) {
		return nil, errUnknown
	}
	all := b.course.Entries(m.Lessons[at].Items)
	var fresh []*course.Entry
	for _, e := range all {
		if !known(e.ID) {
			fresh = append(fresh, e)
		}
	}
	if len(fresh) == 0 {
		fresh = all
	}
	fresh = fresh[:min(len(fresh), 8)]
	var out []*Exercise
	for at := 0; at < len(fresh); at += 3 {
		chunk := fresh[at:min(at+3, len(fresh))]
		for _, e := range chunk {
			out = append(out, b.card(e))
		}
		for _, e := range shuffled(b.rand, chunk) {
			out = add(out, b.recognize(e))
		}
	}
	for _, e := range shuffled(b.rand, fresh) {
		out = add(out, b.recall(e))
	}
	out = add(out, b.pairs(shuffled(b.rand, fresh)))
	details := 0
	for i, e := range shuffled(b.rand, fresh) {
		if e.Question == nil {
			out = add(out, b.produce(e))
		}
		if i%2 == 1 && details < 2 {
			if x := b.detail(e); x != nil {
				details++
				out = append(out, x)
			}
		}
	}
	taught := map[string]bool{}
	for _, e := range fresh {
		taught[e.ID] = true
	}
	ready := b.sentencesFor(m, func(s *course.Sentence) bool {
		news := false
		for _, id := range s.Uses {
			if taught[id] {
				news = true
			} else if !known(id) {
				return false
			}
		}
		return news
	})
	for i, s := range ready[:min(2, len(ready))] {
		if i == 0 {
			out = add(out, b.sentence(s, b.sense))
		}
		out = add(out, b.sentence(s, b.build))
	}
	return out, nil
}

func (b *builder) sentencesFor(m *course.Module, fits func(*course.Sentence) bool) []*course.Sentence {
	var out []*course.Sentence
	for _, s := range shuffled(b.rand, m.Sentences) {
		if fits(s) {
			out = append(out, s)
		}
	}
	return out
}

func (b *builder) byStrength(e *course.Entry, c memory.Card) *Exercise {
	switch {
	case c.Stability < 3:
		if b.rand.IntN(2) == 0 {
			return b.recognize(e)
		}
		return b.recall(e)
	case c.Stability < 10:
		if b.rand.IntN(2) == 0 {
			return b.recall(e)
		}
		return b.produce(e)
	}
	if b.rand.IntN(4) == 0 {
		if x := b.detail(e); x != nil {
			return x
		}
	}
	return b.produce(e)
}

func (b *builder) knownSentences(entries []*course.Entry, known func(string) bool, n int) []*Exercise {
	modules := map[string]bool{}
	var pool []*course.Sentence
	for _, e := range entries {
		if modules[e.Module] {
			continue
		}
		modules[e.Module] = true
		m := b.course.Module(e.Lang, e.Module)
		pool = append(pool, b.sentencesFor(m, func(s *course.Sentence) bool {
			for _, id := range s.Uses {
				if !known(id) {
					return false
				}
			}
			return true
		})...)
	}
	var out []*Exercise
	for i, s := range shuffled(b.rand, pool) {
		if len(out) == n {
			break
		}
		switch i % 3 {
		case 0:
			out = add(out, b.sentence(s, b.build))
		case 1:
			out = add(out, b.sentence(s, b.gap, b.hearbuild, b.build))
		default:
			out = add(out, b.sentence(s, b.hearbuild, b.sense))
		}
	}
	return out
}

func (b *builder) review(entries []*course.Entry, card func(string) memory.Card, size int) []*Exercise {
	entries = entries[:min(size, len(entries))]
	var out []*Exercise
	for _, e := range shuffled(b.rand, entries) {
		out = add(out, b.byStrength(e, card(e.ID)))
	}
	known := func(id string) bool { return card(id).Known() }
	return append(out, b.knownSentences(entries, known, min(3, len(out)/4))...)
}

func (b *builder) practice(entries []*course.Entry, card func(string) memory.Card) []*Exercise {
	var out []*Exercise
	for i, e := range entries[:min(practiceSize, len(entries))] {
		if i%4 == 3 {
			if x := b.detail(e); x != nil {
				out = append(out, x)
				continue
			}
		}
		out = add(out, b.byStrength(e, card(e.ID)))
	}
	known := func(id string) bool { return card(id).Known() }
	return shuffled(b.rand, append(out, b.knownSentences(entries, known, 3)...))
}

func (b *builder) prove(entries []*course.Entry, modules []*course.Module, size int) []*Exercise {
	var out []*Exercise
	sentences := size / 6
	for i, e := range shuffled(b.rand, entries) {
		if len(out) >= size-sentences {
			break
		}
		var x *Exercise
		switch i % 6 {
		case 0, 3:
			x = b.first(e, b.question, b.meaning)
		case 1:
			x = b.first(e, b.question, b.listen, b.word)
		case 2:
			x = b.first(e, b.question, b.typed, b.phrase, b.word)
		case 4:
			x = b.first(e, b.question, b.hear, b.word)
		case 5:
			if x = b.detail(e); x == nil {
				x = b.first(e, b.question, b.typed, b.word)
			}
		}
		out = add(out, x)
	}
	var pool []*course.Sentence
	for _, m := range modules {
		pool = append(pool, m.Sentences...)
	}
	for i, s := range shuffled(b.rand, pool) {
		if i >= sentences {
			break
		}
		if i%2 == 0 {
			out = add(out, b.sentence(s, b.build))
		} else {
			out = add(out, b.sentence(s, b.gap, b.hearbuild, b.build))
		}
	}
	return shuffled(b.rand, out)
}

func (b *builder) exam(l *course.Language) []*Exercise {
	var entries []*course.Entry
	per := examSize/len(l.Modules) + 1
	for _, m := range l.Modules {
		own := shuffled(b.rand, b.pool(m.ID))
		entries = append(entries, own[:min(per, len(own))]...)
	}
	return b.prove(entries, l.Modules, examSize)
}

func (b *builder) belt(belt *course.Belt) []*Exercise {
	var throws, holds []*course.Entry
	for _, e := range b.pool("judo") {
		if e.Kyo == belt.Kyo {
			throws = append(throws, e)
		}
		if e.Group == "osaekomi" && len(holds) < belt.Holds {
			holds = append(holds, e)
		}
	}
	asked := map[string]bool{}
	var out []*Exercise
	take := func(list []*Exercise, n int) {
		for _, x := range shuffled(b.rand, list) {
			if n > 0 && !asked[x.Entry] {
				asked[x.Entry] = true
				out = append(out, x)
				n--
			}
		}
	}
	names := func(list []*course.Entry) []*Exercise {
		var x []*Exercise
		for i, e := range list {
			if i%2 == 0 {
				x = add(x, b.first(e, b.meaning))
			} else {
				x = add(x, b.first(e, b.word))
			}
		}
		return x
	}
	take(names(shuffled(b.rand, throws)), 4)
	take(names(shuffled(b.rand, holds)), 2)
	terms, sorting := b.beltTheory(belt)
	take(sorting, 3)
	take(terms, 14-len(out))
	var earlier []*Exercise
	for _, o := range b.lang.Belts {
		if o.Grade > belt.Grade {
			t, _ := b.beltTheory(o)
			earlier = append(earlier, t...)
		}
	}
	take(earlier, beltSize-len(out))
	take(append(terms, sorting...), beltSize-len(out))
	take(names(append(throws, holds...)), beltSize-len(out))
	return shuffled(b.rand, out)
}

func (b *builder) beltTheory(belt *course.Belt) (terms, sorting []*Exercise) {
	for _, e := range b.course.Entries(belt.Enter) {
		switch b.rand.IntN(3) {
		case 0:
			terms = add(terms, b.first(e, b.question, b.word))
		case 1:
			terms = add(terms, b.first(e, b.question, b.listen, b.meaning))
		default:
			terms = add(terms, b.first(e, b.question, b.meaning))
		}
	}
	for _, e := range b.pool("judo") {
		switch {
		case e.Kyo > 0 && e.Kyo == belt.Groups && e.Kyo == belt.Kyos:
			if b.rand.IntN(2) == 0 {
				sorting = add(sorting, b.first(e, b.kyo))
			} else {
				sorting = add(sorting, b.first(e, b.group))
			}
		case e.Kyo > 0 && e.Kyo == belt.Groups:
			sorting = add(sorting, b.first(e, b.group))
		case belt.Ground && slices.Contains(ground, e.Group):
			sorting = add(sorting, b.first(e, b.group))
		}
	}
	for _, e := range b.course.Entries(belt.Series) {
		sorting = add(sorting, b.first(e, b.series))
	}
	return terms, sorting
}

func weakest(entries []*course.Entry, card func(string) memory.Card, day int) []*course.Entry {
	var known []*course.Entry
	for _, e := range entries {
		if card(e.ID).Known() {
			known = append(known, e)
		}
	}
	sort.SliceStable(known, func(i, j int) bool {
		a, b := card(known[i].ID), card(known[j].ID)
		return a.Recall(day)-0.05*float64(a.Lapses) < b.Recall(day)-0.05*float64(b.Lapses)
	})
	return known
}

func due(entries []*course.Entry, card func(string) memory.Card, day int) []*course.Entry {
	var out []*course.Entry
	for _, e := range entries {
		if c := card(e.ID); c.Known() && c.Due <= day {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return card(out[i].ID).Recall(day) < card(out[j].ID).Recall(day) })
	return out
}
