package session

import (
	"slices"
	"strings"

	"linguae/internal/course"
)

const punctuation = ".,;:!?…。、？！"

func bareToken(t course.Token) course.Token {
	text := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(t.Text), punctuation+" "))
	if len(t.Ruby) == 0 {
		return course.Token{Text: text}
	}
	ruby := slices.Clone(t.Ruby)
	last := len(ruby) - 1
	ruby[last].Base = strings.TrimRight(ruby[last].Base, punctuation)
	if ruby[last].Base == "" {
		ruby = ruby[:last]
	}
	return course.Token{Text: text, Ruby: ruby}
}

func (b *builder) lowered(t course.Token, module string) course.Token {
	if b.lang.Code == course.Japanese || t.Text == "I" || strings.HasPrefix(t.Text, "I'") {
		return t
	}
	for _, e := range b.pool(module) {
		if e.Word == t.Text {
			return t
		}
	}
	first := []rune(t.Text)
	t.Text = strings.ToLower(string(first[0])) + string(first[1:])
	return t
}

func (b *builder) pieces(s *course.Sentence) []course.Token {
	out := make([]course.Token, 0, len(s.Tokens))
	start := true
	for _, t := range s.Tokens {
		p := bareToken(t)
		if start {
			p = b.lowered(p, s.Module)
		}
		start = strings.ContainsAny(t.Text, ".!?。？！")
		if p.Text != "" {
			out = append(out, p)
		}
	}
	return out
}

func (b *builder) tiles(s *course.Sentence, extra int) *Exercise {
	x := &Exercise{Mode: "tiles", Sentence: s.ID, text: s.Text}
	used := map[string]bool{}
	var tiles []course.Token
	for _, p := range b.pieces(s) {
		x.order = append(x.order, p.Text)
		used[p.Text] = true
		tiles = append(tiles, p)
	}
	var others []course.Token
	for _, o := range b.course.Module(b.lang.Code, s.Module).Sentences {
		if o.ID != s.ID {
			others = append(others, b.pieces(o)...)
		}
	}
	for _, p := range shuffled(b.rand, others) {
		if extra > 0 && !used[p.Text] {
			used[p.Text] = true
			tiles = append(tiles, p)
			extra--
		}
	}
	for _, p := range shuffled(b.rand, tiles) {
		x.Options = append(x.Options, Option{Text: p.Text, Ruby: p.Ruby, Kana: course.Reading(p.Ruby)})
	}
	return x
}

func (b *builder) build(s *course.Sentence) *Exercise {
	x := b.tiles(s, 3)
	x.Type, x.Ask = "build", "Put the sentence in "+b.lang.Name
	x.Prompt = Prompt{Text: b.gloss(s.Meaning)}
	return x
}

func (b *builder) hearbuild(s *course.Sentence) *Exercise {
	audio := b.voice(s.ID)
	if audio == nil {
		return nil
	}
	x := b.tiles(s, 3)
	x.Type, x.Ask = "hearbuild", "Build what you hear"
	x.Prompt = Prompt{Audio: audio, Hidden: true}
	return x
}

func (b *builder) sense(s *course.Sentence) *Exercise {
	seen := map[string]bool{b.gloss(s.Meaning): true}
	var wrong []Option
	for _, o := range shuffled(b.rand, b.course.Module(b.lang.Code, s.Module).Sentences) {
		if g := b.gloss(o.Meaning); !seen[g] && len(wrong) < 3 {
			seen[g] = true
			wrong = append(wrong, Option{Text: g})
		}
	}
	x := &Exercise{Type: "sense", Ask: "What does the sentence say?", Sentence: s.ID,
		Prompt: Prompt{Text: s.Text, Tokens: s.Tokens, Romaji: s.Romaji, Audio: b.voice(s.ID)}}
	return b.choose(x, Option{Text: b.gloss(s.Meaning)}, wrong)
}

func (b *builder) gap(s *course.Sentence) *Exercise {
	for _, id := range shuffled(b.rand, s.Uses) {
		e := b.course.Entry(id)
		if e == nil {
			continue
		}
		for i, t := range s.Tokens {
			p := bareToken(t)
			right, wrong := b.gapOptions(e, p)
			if len(wrong) < 2 {
				continue
			}
			x := &Exercise{Type: "gap", Ask: "Fill the gap", Entry: e.ID, Sentence: s.ID, text: s.Text}
			tokens := slices.Clone(s.Tokens)
			tail := strings.TrimPrefix(t.Text, p.Text)
			tokens[i] = course.Token{Text: tail}
			at := i
			x.Prompt = Prompt{Text: b.gloss(s.Meaning), Tokens: tokens, Gap: &at}
			return b.choose(x, right, wrong)
		}
	}
	return nil
}

func (b *builder) gapOptions(e *course.Entry, p course.Token) (Option, []Option) {
	text := p.Text
	matches := func(w string) bool { return strings.EqualFold(w, text) }
	if e.Lang != course.Japanese {
		var others []Option
		found := false
		seen := map[string]bool{strings.ToLower(text): true}
		for _, f := range shuffled(b.rand, forms(e)) {
			if matches(f.text) {
				found = true
			} else if !seen[f.text] {
				seen[f.text] = true
				others = append(others, Option{Text: f.text})
			}
		}
		if found && len(others) >= 2 {
			return Option{Text: text}, others[:min(3, len(others))]
		}
	}
	_, noun := splitArticle(e.Word)
	if !matches(e.Word) && !(e.Lang == course.French && matches(noun)) {
		return Option{}, nil
	}
	show := wordOption
	if e.Lang == course.French && !matches(e.Word) {
		show = func(d *course.Entry) Option { _, n := splitArticle(d.Word); return Option{Text: n} }
	}
	fits := func(d *course.Entry) bool {
		return d.Kind == e.Kind && (d.Sign != "") == (e.Sign != "") && d.Gender == e.Gender
	}
	return show(e), options(b.distractors(e, 3, func(d *course.Entry) string { return show(d).Text }, fits), show)
}

var (
	linking      = strings.Fields("et sed quam an sī ergō nec aut")
	prepositions = strings.Fields("in ad cum sine ex dē per prō nōn ūsque")
)

func (x *Exercise) acceptsOrder(lang string, given []string) (bool, bool) {
	if slices.Equal(given, x.order) {
		return true, true
	}
	if lang != course.Latin || x.Sentence == "" || len(given) != len(x.order) || strings.ContainsAny(strings.TrimRight(x.text, punctuation), punctuation) {
		return false, false
	}
	a, c := slices.Clone(given), slices.Clone(x.order)
	slices.Sort(a)
	slices.Sort(c)
	if !slices.Equal(a, c) {
		return false, false
	}
	after := map[string]string{}
	for i, w := range x.order {
		if slices.Contains(linking, w) {
			return false, false
		}
		if i+1 < len(x.order) {
			after[w] = x.order[i+1]
		}
	}
	for i, w := range given {
		if slices.Contains(prepositions, w) && (i+1 >= len(given) || given[i+1] != after[w]) {
			return false, false
		}
	}
	return true, false
}
