package course

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"linguae/internal/grammar"
)

var (
	aside  = regexp.MustCompile(`\s*\([^)]*\)`)
	toVerb = regexp.MustCompile(`^to `)
)

func (c *Course) add(mf *moduleFile, sounds map[string]string) error {
	for _, lang := range c.Languages {
		if len(mf.only) > 0 && !slices.Contains(mf.only, lang.Code) {
			continue
		}
		m := &Module{ID: mf.module.ID, Title: mf.module.Title, About: mf.module.About, Picture: mf.module.Picture, Guides: mf.guides[lang.Code]}
		built := map[string]bool{}
		for _, r := range mf.records {
			e, err := r.entry(mf, lang.Code, sounds)
			if err != nil {
				return err
			}
			if e == nil {
				continue
			}
			if c.entries[e.ID] != nil {
				return fail(mf.name, r.line, "repeated key %s", r.key)
			}
			c.entries[e.ID] = e
			built[mf.module.ID+"."+r.key] = true
		}
		for _, l := range mf.lessons {
			lesson := &Lesson{Title: l.title, About: l.about.orNil(), Section: l.section.orNil()}
			for _, key := range l.items {
				id := lang.Code + "." + key
				if built[key] {
					lesson.Items = append(lesson.Items, id)
				} else if !strings.HasPrefix(key, mf.module.ID+".") {
					if c.entries[id] == nil {
						return fail(mf.name, 0, "lesson %s uses the unknown %s", l.title.En, id)
					}
					lesson.Items = append(lesson.Items, id)
				}
			}
			if len(lesson.Items) > 0 {
				m.Lessons = append(m.Lessons, lesson)
			}
		}
		for i, r := range mf.says {
			s, err := r.sentence(mf, lang.Code, i+1)
			if err != nil {
				return err
			}
			if s == nil {
				continue
			}
			for _, key := range strings.Fields(r.uses(lang.Code)) {
				if !slices.ContainsFunc(mf.records, func(o *record) bool { return o.key == key }) {
					return fail(mf.name, r.line, "the sentence uses the unknown %s", key)
				}
				if built[mf.module.ID+"."+key] {
					s.Uses = append(s.Uses, lang.Code+"."+mf.module.ID+"."+key)
				}
			}
			if len(s.Uses) == 0 {
				return fail(mf.name, r.line, "the %s sentence uses no word of the module", lang.Code)
			}
			c.sentences[s.ID] = s
			m.Sentences = append(m.Sentences, s)
		}
		lang.Modules = append(lang.Modules, m)
		c.modules[lang.Code+"."+m.ID] = m
	}
	return nil
}

func (r *record) entry(mf *moduleFile, lang string, sounds map[string]string) (*Entry, error) {
	if slices.Contains(r.skip, lang) {
		return nil, nil
	}
	e := &Entry{
		ID: lang + "." + mf.module.ID + "." + r.key, Lang: lang, Module: mf.module.ID, Key: r.key,
		Kind: r.kind, Meaning: r.text, Question: r.ask,
	}
	if r.ask != nil {
		if len(r.ask.Wrong) != 3 || r.ask.Right.Empty() || r.ask.Why.Empty() {
			return nil, fail(mf.name, r.line, "question %s needs an answer, three wrong ones and a reason", r.key)
		}
		return e, nil
	}
	l := r.langs[lang]
	if l == nil {
		l = &langRecord{}
	}
	if l.text == "" {
		if lang != English {
			return nil, fail(mf.name, r.line, "%s has no %s line", r.key, lang)
		}
		l.text = toVerb.ReplaceAllString(aside.ReplaceAllString(r.text.En, ""), "")
	}
	switch {
	case strings.HasPrefix(r.mark, "="):
		e.Sign = strings.TrimPrefix(r.mark, "=")
	case strings.HasPrefix(r.mark, "#"):
		e.Colors = strings.Fields(r.mark)
	default:
		e.Picture = r.mark
	}
	if l.gloss != "" {
		e.Meaning = pair(l.gloss)
	}
	if l.note != "" {
		if lang == English {
			e.Note = &Text{Pt: l.note}
		} else {
			e.Note = pair(l.note).orNil()
			if e.Note.Pt == "" {
				return nil, fail(mf.name, r.line, "the %s note of %s needs both languages", lang, r.key)
			}
		}
	}
	f := fields(l.text)
	if lang == Japanese {
		e.japanese(f, l.accept, mf.module.ID, r.key)
	} else {
		forms := list(f[0])
		e.Word, e.Forms = forms[0], forms[1:]
		e.Accept = list(l.accept)
		e.IPA = sounds[e.ID]
		if e.IPA == "" {
			return nil, fail(mf.name, r.line, "%s has no transcription", e.ID)
		}
		if lang == Latin {
			e.Church = sounds[e.ID+"+church"]
		}
		if lang != English {
			e.Grammar = at(f, 1)
			e.Gender = gender(e.Grammar)
		}
		e.Table = table(e, at(f, 2), l.table)
		if l.table != "" && e.Table == nil {
			return nil, fail(mf.name, r.line, "could not read the %s forms of %s", lang, r.key)
		}
	}
	if len(r.move) >= 3 {
		e.Kind, e.Group = "technique", r.move[0]
		e.Kyo, _ = strconv.Atoi(r.move[1])
		e.Video, e.Kodokan = r.move[2], len(r.move) == 3
	}
	return e, nil
}

func (r *record) sentence(mf *moduleFile, lang string, n int) (*Sentence, error) {
	l := r.langs[lang]
	text := r.text.En
	if lang != English {
		if l == nil || l.text == "" {
			return nil, nil
		}
		text = l.text
	}
	s := &Sentence{
		ID: lang + "." + mf.module.ID + ".s" + strconv.Itoa(n), Lang: lang, Module: mf.module.ID, Meaning: r.text,
	}
	if l != nil && l.note != "" {
		s.Note = pair(l.note).orNil()
	}
	if l != nil && l.gloss != "" {
		s.Meaning = pair(l.gloss)
	}
	if lang == Japanese {
		var words []string
		for _, t := range strings.Fields(text) {
			ruby := ParseRuby(t)
			s.Tokens = append(s.Tokens, Token{Text: Surface(ruby), Ruby: ruby})
			s.Text += Surface(ruby)
			words = append(words, Reading(ruby))
		}
		s.Romaji = sentenceRomaji(words)
		return s, nil
	}
	s.Text = text
	for _, t := range strings.Fields(text) {
		if n := len(s.Tokens); n > 0 && strings.Trim(t, "?!:;.,«»") == "" {
			s.Tokens[n-1].Text += " " + t
			continue
		}
		s.Tokens = append(s.Tokens, Token{Text: t})
	}
	return s, nil
}

func (r *record) uses(lang string) string {
	if l := r.langs[lang]; l != nil && l.uses != "" {
		return l.uses
	}
	return r.key
}

func list(s string) []string {
	var out []string
	for _, x := range strings.Split(s, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

func gender(grammar string) string {
	f := strings.Fields(grammar)
	if len(f) == 0 {
		return ""
	}
	g := strings.TrimSuffix(f[0], ".")
	if len(f) > 1 && (f[1] == "f." || f[1] == "m.") {
		return ""
	}
	if g == "m" || g == "f" || g == "n" {
		return g
	}
	return ""
}

func (e *Entry) japanese(f []string, accept, module, key string) {
	words := strings.Fields(f[0])
	readings := make([]string, len(words))
	for i, w := range words {
		ruby := ParseRuby(w)
		readings[i] = Reading(ruby)
		e.Ruby = append(e.Ruby, ruby...)
	}
	e.Word, e.Kana = Surface(e.Ruby), Reading(e.Ruby)
	e.Romaji = phraseRomaji(readings)
	if module == "judo" && !strings.ContainsAny(key, "0123456789") {
		e.Romaji = key
	}
	if n, err := strconv.Atoi(at(f, 1)); err == nil {
		e.Pitch = &n
	}
	e.Class = at(f, 2)
	for _, a := range list(accept) {
		x := ParseRuby(strings.ReplaceAll(a, " ", ""))
		e.Accept = append(e.Accept, Surface(x), Reading(x))
	}
	if e.Class != "" {
		e.Table = grammar.JapaneseVerb(e.Word, e.Kana, e.Class)
	} else if e.Kind == "adj" {
		e.Table = grammar.JapaneseAdjective(e.Word, e.Kana)
	}
}

func table(e *Entry, plural, raw string) *grammar.Table {
	switch {
	case e.Lang == English:
		if e.Kind == "verb" && len(e.Forms) == 2 {
			return grammar.EnglishVerb(e.Word, e.Forms[0], e.Forms[1])
		}
	case strings.Contains(raw, ":") && e.Grammar == "":
		t := &grammar.Table{}
		for _, row := range pairs(raw) {
			t.Rows = append(t.Rows, grammar.Row{Label: strings.ToUpper(row[0][:1]) + row[0][1:], Cells: []grammar.Cell{{Text: row[1]}}})
		}
		return t
	case raw != "" && !strings.Contains(raw, ":"):
		if e.Lang == French {
			return grammar.FrenchPresent(list(raw))
		}
		return grammar.LatinPresent(list(raw))
	case e.Lang == Latin && e.Kind == "noun" && len(e.Forms) == 1 && plural != "-":
		n := grammar.LatinNoun{
			Nominative: e.Word, Genitive: e.Forms[0], Gender: e.Grammar[:1],
			PluralOnly: strings.HasSuffix(e.Grammar, "pl."), Singular: plural == "sg", Irregular: pairs(raw),
		}
		if plural != "sg" {
			n.Plural = plural
		}
		return n.Decline()
	}
	return nil
}

func pairs(raw string) [][2]string {
	var out [][2]string
	for _, row := range strings.Split(raw, ";") {
		if k, v, ok := strings.Cut(row, ":"); ok {
			out = append(out, [2]string{strings.TrimSpace(k), strings.TrimSpace(v)})
		}
	}
	return out
}
