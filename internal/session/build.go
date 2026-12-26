package session

import (
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"linguae/internal/course"
)

type Voices interface {
	Find(id string) string
	Number(lang string, n int) string
}

type builder struct {
	course     *course.Course
	lang       *course.Language
	portuguese bool
	voices     Voices
	rand       *rand.Rand
	pools      map[string][]*course.Entry
}

func (b *builder) gloss(t course.Text) string {
	if b.portuguese && t.Pt != "" || t.En == "" {
		return t.Pt
	}
	return t.En
}

func (b *builder) voice(id string) []string {
	if p := b.voices.Find(id); p != "" {
		return []string{p}
	}
	return nil
}

func shuffled[T any](r *rand.Rand, list []T) []T {
	out := slices.Clone(list)
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

func (b *builder) pool(module string) []*course.Entry {
	if p, ok := b.pools[module]; ok {
		return p
	}
	p := b.course.ModuleEntries(b.course.Module(b.lang.Code, module))
	b.pools[module] = p
	return p
}

func (b *builder) lessonOf(e *course.Entry) map[string]bool {
	near := map[string]bool{}
	for _, l := range b.course.Module(e.Lang, e.Module).Lessons {
		if slices.Contains(l.Items, e.ID) {
			for _, id := range l.Items {
				near[id] = true
			}
		}
	}
	return near
}

func sound(e *course.Entry) string {
	if e.Lang == course.Japanese {
		return course.Hiragana(e.Kana)
	}
	if e.IPA != "" {
		return strings.Split(e.IPA, ", ")[0]
	}
	return e.Word
}

func (b *builder) confusable(e, d *course.Entry) bool {
	if d.ID == e.ID || d.Question != nil || dropMacrons(d.Word) == dropMacrons(e.Word) || b.gloss(d.Meaning) == b.gloss(e.Meaning) || sound(d) == sound(e) {
		return true
	}
	return slices.Contains(e.Accept, d.Word) || slices.Contains(d.Accept, e.Word)
}

func similarity(a, b string) float64 {
	shared := 0
	for i := 0; i+2 <= len(a); i++ {
		if strings.Contains(b, a[i:i+2]) {
			shared++
		}
	}
	return float64(2*shared) / float64(max(1, len(a)+len(b)-2))
}

func spelling(e *course.Entry) string {
	if e.Lang == course.Japanese {
		return e.Romaji
	}
	return fold(e.Word)
}

func (b *builder) distractors(e *course.Entry, n int, key func(*course.Entry) string, fits func(*course.Entry) bool) []*course.Entry {
	near := b.lessonOf(e)
	seen := map[string]bool{key(e): true}
	var candidates []*course.Entry
	for _, d := range shuffled(b.rand, b.pool(e.Module)) {
		if b.confusable(e, d) || (fits != nil && !fits(d)) {
			continue
		}
		candidates = append(candidates, d)
	}
	score := func(d *course.Entry) int {
		s := 0
		if d.Kind == e.Kind {
			s += 8
		}
		if (d.Sign != "") == (e.Sign != "") {
			s += 6
		}
		if near[d.ID] {
			s += 4
		}
		if d.Group == e.Group {
			s += 2
		}
		return s
	}
	sort.SliceStable(candidates, func(i, j int) bool { return score(candidates[i]) > score(candidates[j]) })
	alike, at := 0.35, -1
	for i, d := range candidates {
		if s := similarity(spelling(e), spelling(d)); d.Kind == e.Kind && s > alike {
			alike, at = s, i
		}
	}
	if at > 0 {
		d := candidates[at]
		candidates = append([]*course.Entry{d}, slices.Delete(candidates, at, at+1)...)
	}
	var out []*course.Entry
	for _, d := range candidates {
		if k := key(d); k != "" && !seen[k] && len(out) < n {
			seen[k] = true
			out = append(out, d)
		}
	}
	return out
}

func wordOption(e *course.Entry) Option {
	return Option{Entry: e.ID, Text: e.Word, Ruby: e.Ruby, Kana: e.Kana, Romaji: e.Romaji}
}

func (b *builder) meaningOption(e *course.Entry) Option {
	if e.Sign != "" {
		return Option{Entry: e.ID, Sign: e.Sign, Text: b.gloss(e.Meaning)}
	}
	return Option{Entry: e.ID, Text: b.gloss(e.Meaning), Colors: e.Colors}
}

func (b *builder) wordPrompt(e *course.Entry) Prompt {
	return Prompt{Text: e.Word, Ruby: e.Ruby, Kana: e.Kana, Romaji: e.Romaji, Audio: b.voice(e.ID)}
}

func (b *builder) meaningPrompt(e *course.Entry) Prompt {
	return Prompt{Text: b.gloss(e.Meaning), Picture: e.Picture, Colors: e.Colors, Sign: e.Sign}
}

func (b *builder) choose(x *Exercise, right Option, wrong []Option) *Exercise {
	if len(wrong) == 0 {
		return nil
	}
	x.Mode = "choose"
	x.right = b.rand.IntN(len(wrong) + 1)
	x.Options = slices.Insert(slices.Clone(wrong), x.right, right)
	return x
}

func options(list []*course.Entry, show func(*course.Entry) Option) []Option {
	out := make([]Option, len(list))
	for i, e := range list {
		out[i] = show(e)
	}
	return out
}

func (b *builder) card(e *course.Entry) *Exercise {
	return &Exercise{Type: "card", Mode: "card", Entry: e.ID, Prompt: Prompt{Audio: b.voice(e.ID)}}
}

func (b *builder) meaning(e *course.Entry) *Exercise {
	key := func(d *course.Entry) string { return b.gloss(d.Meaning) }
	x := &Exercise{Type: "meaning", Ask: "What does it mean?", Prompt: b.wordPrompt(e), Entry: e.ID}
	return b.choose(x, b.meaningOption(e), options(b.distractors(e, 3, key, nil), b.meaningOption))
}

func (b *builder) word(e *course.Entry) *Exercise {
	key := func(d *course.Entry) string { return d.Word }
	x := &Exercise{Type: "word", Ask: "How do you say it in " + b.lang.Name + "?", Prompt: b.meaningPrompt(e), Entry: e.ID}
	return b.choose(x, wordOption(e), options(b.distractors(e, 3, key, nil), wordOption))
}

func (b *builder) listen(e *course.Entry) *Exercise {
	audio := b.voice(e.ID)
	if audio == nil {
		return nil
	}
	x := &Exercise{Type: "listen", Ask: "Which one do you hear?", Prompt: Prompt{Audio: audio, Hidden: true}, Entry: e.ID}
	return b.choose(x, wordOption(e), options(b.distractors(e, 3, sound, nil), wordOption))
}

func (b *builder) hear(e *course.Entry) *Exercise {
	audio := b.voice(e.ID)
	if audio == nil {
		return nil
	}
	key := func(d *course.Entry) string { return b.gloss(d.Meaning) }
	x := &Exercise{Type: "hear", Ask: "Listen. What does it mean?", Prompt: Prompt{Audio: audio, Hidden: true}, Entry: e.ID}
	return b.choose(x, b.meaningOption(e), options(b.distractors(e, 3, key, nil), b.meaningOption))
}

func (b *builder) picture(e *course.Entry) *Exercise {
	if e.Picture == "" {
		return nil
	}
	key := func(d *course.Entry) string { return d.Picture }
	wrong := b.distractors(e, 3, key, nil)
	if len(wrong) < 3 {
		return nil
	}
	x := &Exercise{Type: "picture", Ask: "Which one is it?", Prompt: b.wordPrompt(e), Entry: e.ID}
	return b.choose(x, Option{Entry: e.ID, Picture: e.Picture}, options(wrong, func(d *course.Entry) Option { return Option{Entry: d.ID, Picture: d.Picture} }))
}

func hasKanji(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Han, r) })
}

func (b *builder) reading(e *course.Entry) *Exercise {
	if e.Lang != course.Japanese || !hasKanji(e.Word) {
		return nil
	}
	x := &Exercise{Type: "reading", Ask: "How is it read?", Prompt: Prompt{Text: e.Word}, Entry: e.ID}
	option := func(d *course.Entry) Option { return Option{Entry: d.ID, Text: d.Kana, Romaji: d.Romaji} }
	return b.choose(x, option(e), options(b.distractors(e, 3, sound, nil), option))
}

func (b *builder) kanji(e *course.Entry) *Exercise {
	if e.Lang != course.Japanese || !hasKanji(e.Word) {
		return nil
	}
	x := &Exercise{Type: "kanji", Ask: "How is it written?", Entry: e.ID,
		Prompt: Prompt{Text: e.Kana, Romaji: e.Romaji, Gloss: b.gloss(e.Meaning), Audio: b.voice(e.ID)}}
	option := func(d *course.Entry) Option { return Option{Entry: d.ID, Text: d.Word} }
	key := func(d *course.Entry) string { return d.Word }
	return b.choose(x, option(e), options(b.distractors(e, 3, key, func(d *course.Entry) bool { return hasKanji(d.Word) }), option))
}

func typeable(e *course.Entry) bool {
	text := e.Word
	if e.Lang == course.Japanese {
		text = e.Romaji
	}
	return e.Question == nil && !strings.Contains(e.Word, "…") && !strings.Contains(e.Word, "...") &&
		utf8.RuneCountInString(text) <= 24 && len(strings.Fields(text)) <= 3
}

var keyboards = map[string][]string{
	course.Latin:  {"ā", "ē", "ī", "ō", "ū", "ȳ"},
	course.French: {"à", "â", "ç", "é", "è", "ê", "ë", "î", "ï", "ô", "ù", "û", "œ"},
}

func (b *builder) typed(e *course.Entry) *Exercise {
	if !typeable(e) {
		return nil
	}
	ask := "Write it in " + b.lang.Name
	if b.lang.Code == course.Japanese {
		ask = "Write it in rōmaji, kana or kanji"
	}
	return &Exercise{Type: "type", Mode: "type", Ask: ask, Prompt: b.meaningPrompt(e), Keys: keyboards[b.lang.Code], Entry: e.ID}
}

func (b *builder) dictation(e *course.Entry) *Exercise {
	audio := b.voice(e.ID)
	if audio == nil || !typeable(e) {
		return nil
	}
	return &Exercise{Type: "dictation", Mode: "type", Ask: "Write what you hear", Prompt: Prompt{Audio: audio, Hidden: true},
		Keys: keyboards[b.lang.Code], Entry: e.ID}
}

func (b *builder) phrase(e *course.Entry) *Exercise {
	words := strings.Fields(strings.NewReplacer("…", "", "...", "").Replace(e.Word))
	if e.Lang == course.Japanese || len(words) < 3 {
		return nil
	}
	s := &course.Sentence{Lang: e.Lang, Module: e.Module, Text: e.Word}
	for _, w := range words {
		if strings.Trim(w, "?!.,") != "" {
			s.Tokens = append(s.Tokens, course.Token{Text: w})
		}
	}
	x := b.tiles(s, 2)
	x.Type, x.Ask, x.Prompt, x.Entry = "build", "Put the words in order", b.meaningPrompt(e), e.ID
	x.text = e.Word
	return x
}

func (b *builder) question(e *course.Entry) *Exercise {
	q := e.Question
	if q == nil {
		return nil
	}
	x := &Exercise{Type: "question", Ask: "Choose the answer", Prompt: Prompt{Text: b.gloss(q.Ask)}, Entry: e.ID, why: b.gloss(q.Why)}
	var wrong []Option
	for _, w := range q.Wrong {
		wrong = append(wrong, Option{Text: b.gloss(w)})
	}
	return b.choose(x, Option{Text: b.gloss(q.Right)}, shuffled(b.rand, wrong))
}

var (
	standing = []string{"te", "koshi", "ashi", "sutemi"}
	ground   = []string{"osaekomi", "shime", "kansetsu"}
	groups   = map[string]course.Text{
		"te":       {En: "Te-waza (hand)", Pt: "Te-waza (mão)"},
		"koshi":    {En: "Koshi-waza (hip)", Pt: "Koshi-waza (quadril)"},
		"ashi":     {En: "Ashi-waza (foot, leg)", Pt: "Ashi-waza (pé, perna)"},
		"sutemi":   {En: "Sutemi-waza (sacrifice)", Pt: "Sutemi-waza (sacrifício)"},
		"osaekomi": {En: "Osaekomi-waza (hold)", Pt: "Osaekomi-waza (imobilização)"},
		"shime":    {En: "Shime-waza (choke)", Pt: "Shime-waza (estrangulamento)"},
		"kansetsu": {En: "Kansetsu-waza (armlock)", Pt: "Kansetsu-waza (chave de braço)"},
	}
	kyos   = []string{"1st kyo", "2nd kyo", "3rd kyo", "4th kyo"}
	series = []string{"te", "koshi", "ashi"}
)

func fixed(x *Exercise, texts []string, right int) *Exercise {
	x.Mode, x.right = "choose", right
	for _, t := range texts {
		x.Options = append(x.Options, Option{Text: t})
	}
	return x
}

func (b *builder) group(e *course.Entry) *Exercise {
	set := standing
	if slices.Contains(ground, e.Group) {
		set = ground
	}
	at := slices.Index(set, e.Group)
	if at < 0 {
		return nil
	}
	var texts []string
	for _, g := range set {
		texts = append(texts, b.gloss(groups[g]))
	}
	return fixed(&Exercise{Type: "group", Ask: "Which group does it belong to?", Prompt: b.wordPrompt(e), Entry: e.ID}, texts, at)
}

func (b *builder) kyo(e *course.Entry) *Exercise {
	if e.Kyo == 0 {
		return nil
	}
	return fixed(&Exercise{Type: "kyo", Ask: "Which kyo is it from?", Prompt: b.wordPrompt(e), Entry: e.ID}, kyos, e.Kyo-1)
}

func (b *builder) series(e *course.Entry) *Exercise {
	at := slices.Index(series, e.Group)
	if at < 0 {
		return nil
	}
	return fixed(&Exercise{Type: "series", Ask: "In which series of the nage-no-kata is it?", Prompt: b.wordPrompt(e), Entry: e.ID},
		[]string{"1st series", "2nd series", "3rd series"}, at)
}

func (b *builder) gender(e *course.Entry) *Exercise {
	if e.Gender == "" || strings.Contains(e.Grammar, "pl.") {
		return nil
	}
	x := &Exercise{Type: "gender", Prompt: b.wordPrompt(e), Entry: e.ID}
	switch e.Lang {
	case course.Latin:
		x.Ask = "Which gender?"
		return fixed(x, []string{"masculine", "feminine", "neuter"}, strings.Index("mfn", e.Gender))
	case course.French:
		article, noun := splitArticle(e.Word)
		x.Prompt = Prompt{Text: noun, Gloss: b.gloss(e.Meaning)}
		x.Ask = "Which article?"
		if article == "l'" {
			return fixed(x, []string{"un", "une"}, strings.Index("mf", e.Gender))
		}
		return fixed(x, []string{"le", "la"}, strings.Index("mf", e.Gender))
	}
	return nil
}

type formCell struct {
	label string
	text  string
	kana  string
}

func forms(e *course.Entry) []formCell {
	if e.Table == nil {
		return nil
	}
	var out []formCell
	for _, r := range e.Table.Rows {
		for i, c := range r.Cells {
			label := r.Label
			if len(e.Table.Columns) > 1 {
				label += ", " + strings.ToLower(e.Table.Columns[i])
			}
			text := c.Text
			if e.Lang == course.French {
				label = strings.Split(label, ",")[0]
				text = strings.TrimPrefix(strings.TrimPrefix(text, label+" "), "j'")
			} else if e.Lang == course.Latin && e.Kind == "verb" {
				label = strings.Split(label, ",")[0]
			}
			if text != "—" && !strings.Contains(text, ",") {
				out = append(out, formCell{label, text, c.Kana})
			}
		}
	}
	return out
}

func (b *builder) form(e *course.Entry) *Exercise {
	all := forms(e)
	var asked []formCell
	for _, f := range all {
		if f.text != e.Word {
			asked = append(asked, f)
		}
	}
	if len(asked) == 0 {
		return nil
	}
	f := asked[b.rand.IntN(len(asked))]
	if e.Lang == course.Latin && e.Kind != "verb" {
		same := 0
		for _, o := range all {
			if o.text == f.text {
				same++
			}
		}
		if same > 2 {
			return nil
		}
	}
	seen := map[string]bool{f.text: true}
	var wrong []Option
	for _, o := range shuffled(b.rand, all) {
		if !seen[o.text] && len(wrong) < 3 {
			seen[o.text] = true
			wrong = append(wrong, Option{Text: o.text, Kana: o.kana})
		}
	}
	x := &Exercise{Type: "form", Entry: e.ID, Prompt: Prompt{Text: e.Word, Ruby: e.Ruby, Gloss: b.gloss(e.Meaning)}}
	if e.Kind == "verb" && (e.Lang == course.Latin || e.Lang == course.French) {
		x.Ask = "Complete with the present tense"
		x.Prompt.Text = f.label + " ___"
		x.Prompt.Gloss = e.Word + ": " + b.gloss(e.Meaning)
	} else {
		x.Ask = "Which form is it? " + f.label
	}
	return b.choose(x, Option{Text: f.text, Kana: f.kana}, wrong)
}

func (b *builder) pairs(entries []*course.Entry) *Exercise {
	x := &Exercise{Type: "pairs", Mode: "pairs", Ask: "Match the pairs"}
	words, meanings := map[string]bool{}, map[string]bool{}
	for _, e := range entries {
		g := b.gloss(e.Meaning)
		if e.Question != nil || words[sound(e)] || meanings[g] || len(x.Pairs) == 5 {
			continue
		}
		words[sound(e)], meanings[g] = true, true
		x.Pairs = append(x.Pairs, Pair{Entry: e.ID, Audio: b.voice(e.ID), Word: wordOption(e), Match: b.meaningOption(e)})
		x.words = append(x.words, e.ID)
	}
	if len(x.Pairs) < 4 {
		return nil
	}
	return x
}
