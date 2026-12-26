package session

import (
	"slices"
	"strconv"
	"strings"

	"linguae/internal/course"
	"linguae/internal/numbers"
)

type Drill struct {
	What string `json:"what"`
	Max  int    `json:"max"`
}

const drillLength = 12

func (b *builder) number(n int) (Prompt, numbers.Word) {
	w := numbers.Say(b.lang.Code, n)
	p := Prompt{Text: w.Text, Audio: b.numberVoice(n)}
	if w.Kana != "" {
		p.Kana, p.Romaji = w.Kana, course.Romaji(w.Kana)
	}
	return p, w
}

func (b *builder) numberVoice(n int) []string {
	if path := b.voices.Number(b.lang.Code, n); path != "" {
		return []string{path}
	}
	return nil
}

func (b *builder) pick(max int) int {
	switch {
	case max <= 20:
		return b.rand.IntN(max + 1)
	case b.rand.IntN(5) == 0:
		return b.rand.IntN(max/10 + 1)
	}
	return max/10 + b.rand.IntN(max-max/10+1)
}

func (b *builder) recorded(max int) []int {
	var out []int
	for n := 0; n <= max; n++ {
		if b.numberVoice(n) != nil {
			out = append(out, n)
		}
	}
	return out
}

func (b *builder) digits(kind, ask string, p Prompt, n int) *Exercise {
	return &Exercise{Type: kind, Mode: "digits", Ask: ask, Prompt: p, number: n, text: strconv.Itoa(n)}
}

func (b *builder) drill(d Drill) []*Exercise {
	top := min(max(d.Max, 10), 10_000)
	seen := map[int]bool{}
	fresh := func(next func() int) int {
		for range 50 {
			if n := next(); !seen[n] {
				seen[n] = true
				return n
			}
		}
		return next()
	}
	var draw func() *Exercise
	switch d.What {
	case "read":
		draw = func() *Exercise {
			n := fresh(func() int { return b.pick(top) })
			p, _ := b.number(n)
			return b.digits("digits", "Write it in digits", p, n)
		}
	case "listen":
		list := b.recorded(top)
		if len(list) == 0 {
			return nil
		}
		draw = func() *Exercise {
			n := fresh(func() int { return list[b.rand.IntN(len(list))] })
			p, w := b.number(n)
			x := b.digits("hearnumber", "Listen and write it in digits", Prompt{Audio: p.Audio, Hidden: true}, n)
			x.kana = w.Text
			return x
		}
	case "write":
		draw = func() *Exercise {
			n := fresh(func() int { return b.pick(top) })
			_, w := b.number(n)
			ask := "Write it in words, in " + b.lang.Name
			if b.lang.Code == course.Japanese {
				ask = "Write it in rōmaji, kana or kanji"
			}
			return &Exercise{Type: "saynumber", Mode: "type", Ask: ask, Prompt: Prompt{Sign: group(n, b.portuguese)},
				Keys: keyboards[b.lang.Code], text: w.Text, kana: w.Kana, words: w.Accept, number: n}
		}
	case "sums":
		draw = func() *Exercise { return b.sum(top) }
	case "signs":
		draw = b.sign(top, fresh)
	}
	if draw == nil {
		return nil
	}
	var out []*Exercise
	for range drillLength {
		if x := draw(); x != nil {
			x.remake = draw
			out = append(out, x)
		}
	}
	return out
}

func (b *builder) sign(top int, fresh func(func() int) int) func() *Exercise {
	switch b.lang.Code {
	case course.Latin:
		return func() *Exercise {
			n := fresh(func() int { return 1 + b.rand.IntN(min(top, 3999)) })
			return b.digits("digits", "Write the Roman numeral in digits", Prompt{Text: numbers.Roman(n)}, n)
		}
	case course.Japanese:
		return func() *Exercise {
			n := fresh(func() int { return 1 + b.rand.IntN(top) })
			return b.digits("digits", "Write the kanji in digits", Prompt{Text: numbers.Say(course.Japanese, n).Text}, n)
		}
	}
	return nil
}

func (b *builder) sum(top int) *Exercise {
	limit := min(top, 100)
	operations := []string{"plus", "minus", "times", "divided-by"}
	op := operations[b.rand.IntN(len(operations))]
	var x, y, result int
	switch op {
	case "plus":
		x, y = 1+b.rand.IntN(limit-1), 1+b.rand.IntN(limit-1)
		if x+y > limit {
			x, y = max(1, x/2), max(1, y/2)
		}
		result = x + y
	case "minus":
		x = 2 + b.rand.IntN(limit-1)
		y = 1 + b.rand.IntN(x-1)
		result = x - y
	case "times":
		x, y = 2+b.rand.IntN(9), 2+b.rand.IntN(9)
		for x*y > limit {
			x, y = max(2, x-1), max(2, y-1)
			if x == 2 && y == 2 {
				break
			}
		}
		result = x * y
	case "divided-by":
		y = 2 + b.rand.IntN(8)
		result = 1 + b.rand.IntN(max(1, min(10, limit/y)))
		x = y * result
	}
	sign := b.course.Entry(b.lang.Code + ".numbers." + op)
	a, _ := b.number(x)
	c, _ := b.number(y)
	space := " "
	if b.lang.Code == course.Japanese {
		space = ""
	}
	p := Prompt{Text: a.Text + space + sign.Word + space + c.Text}
	if b.lang.Code == course.Japanese {
		p.Romaji = a.Romaji + " " + sign.Romaji + " " + c.Romaji
		p.Kana = a.Kana + " " + sign.Kana + " " + c.Kana
	}
	if voice := b.voice(sign.ID); a.Audio != nil && c.Audio != nil && voice != nil {
		p.Audio = slices.Concat(a.Audio, voice, c.Audio)
	}
	out := b.digits("sum", "How much is it?", p, result)
	out.why = strings.Join([]string{strconv.Itoa(x), sign.Sign, strconv.Itoa(y), "=", strconv.Itoa(result)}, " ")
	return out
}

func group(n int, portuguese bool) string {
	s := strconv.Itoa(n)
	if n < 1000 {
		return s
	}
	mark := ","
	if portuguese {
		mark = "."
	}
	return s[:len(s)-3] + mark + s[len(s)-3:]
}

func checkNumber(lang string, x *Exercise, given string) verdict {
	if lang != course.Japanese {
		return checkLatinScript(lang, append([]string{x.text}, x.words...), given, nil)
	}
	e := &course.Entry{Lang: lang, Module: "numbers", Word: x.text, Kana: x.kana, Accept: x.words}
	return checkJapanese(e, given, nil)
}

func checkDigits(x *Exercise, given string) verdict {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		if r >= '０' && r <= '９' {
			return r - '０' + '0'
		}
		return -1
	}, given)
	n, err := strconv.Atoi(digits)
	return verdict{right: err == nil && n == x.number}
}
