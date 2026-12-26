package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"linguae/internal/course"
	"linguae/internal/numbers"
	"linguae/internal/voice"
)

func main() {
	c, err := course.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	line := func(lang, name, text, pitch string) {
		text = strings.NewReplacer("…", "", "...", "").Replace(text)
		fmt.Fprintln(out, strings.Join([]string{voice.File(lang, name), lang, text, pitch}, "\t"))
	}
	for _, l := range c.Languages {
		for _, e := range c.LanguageEntries(l) {
			if e.Question != nil {
				continue
			}
			pitch := ""
			if e.Pitch != nil {
				pitch = strconv.Itoa(*e.Pitch)
			}
			text := e.Word
			if len(e.Ruby) > 0 {
				text = markup(e.Ruby)
			}
			line(l.Code, e.Module+"."+e.Key, text, pitch)
		}
		for _, m := range l.Modules {
			for _, s := range m.Sentences {
				text := s.Text
				if l.Code == course.Japanese {
					text = ""
					for _, t := range s.Tokens {
						text += markup(t.Ruby)
					}
				}
				line(l.Code, strings.TrimPrefix(s.ID, l.Code+"."), text, "")
			}
		}
		for _, n := range recorded() {
			if c.Entry(l.Code+".numbers.n"+strconv.Itoa(n)) == nil {
				w := numbers.Say(l.Code, n)
				text := w.Text
				if w.Kana != "" {
					text = markup([]course.Ruby{{Base: w.Text, Kana: w.Kana}})
				}
				line(l.Code, "numbers."+strconv.Itoa(n), text, "")
			}
		}
	}
}

func markup(ruby []course.Ruby) string {
	var b strings.Builder
	for _, r := range ruby {
		if r.Kana == "" {
			b.WriteString(r.Base)
		} else {
			b.WriteString("{" + r.Base + ":" + r.Kana + "}")
		}
	}
	return b.String()
}

func recorded() []int {
	r := rand.New(rand.NewPCG(33, 25))
	var out []int
	seen := map[int]bool{}
	for n := 0; n <= 100; n++ {
		out = append(out, n)
	}
	for _, span := range [][2]int{{101, 999}, {1000, 9999}} {
		for i := 0; i < 30; {
			if n := span[0] + r.IntN(span[1]-span[0]+1); !seen[n] {
				seen[n] = true
				out = append(out, n)
				i++
			}
		}
	}
	return out
}
