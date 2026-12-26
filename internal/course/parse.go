package course

import (
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
)

type record struct {
	key    string
	text   Text
	mark   string
	kind   string
	skip   []string
	langs  map[string]*langRecord
	move   []string
	ask    *Question
	line   int
	lesson int
}

type langRecord struct{ text, note, accept, gloss, table, uses string }

type lessonRecord struct {
	title, about, section Text
	kind                  string
	items                 []string
}

type moduleFile struct {
	name    string
	module  *Module
	kind    string
	only    []string
	section Text
	lessons []*lessonRecord
	records []*record
	says    []*record
	guides  map[string][]*Guide
}

func fields(s string) []string {
	parts := strings.Split(s, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func at(list []string, i int) string {
	if i < len(list) {
		return list[i]
	}
	return ""
}

func pair(s string) Text {
	f := fields(s)
	return Text{En: f[0], Pt: at(f, 1)}
}

func parse(files fs.FS) (*Course, error) {
	c := &Course{entries: map[string]*Entry{}, sentences: map[string]*Sentence{}, modules: map[string]*Module{}}
	for _, code := range Codes {
		c.Languages = append(c.Languages, &Language{Code: code, Name: names[code][0], Native: names[code][1]})
	}
	list, err := fs.Glob(files, "content/[0-9]*.txt")
	if err != nil {
		return nil, err
	}
	sounds, err := readSounds(files)
	if err != nil {
		return nil, err
	}
	for _, name := range list {
		raw, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		mf, err := readModule(path.Base(name), string(raw))
		if err != nil {
			return nil, err
		}
		if err := c.add(mf, sounds); err != nil {
			return nil, err
		}
	}
	raw, err := fs.ReadFile(files, "content/belts.txt")
	if err != nil {
		return nil, err
	}
	belts, err := readBelts(string(raw))
	if err != nil {
		return nil, err
	}
	c.Language(Japanese).Belts = belts
	return c, nil
}

func readSounds(files fs.FS) (map[string]string, error) {
	raw, err := fs.ReadFile(files, "content/ipa.txt")
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for i, line := range strings.Split(string(raw), "\n") {
		if line == "" {
			continue
		}
		id, ipa, ok := strings.Cut(line, " ")
		if !ok {
			return nil, fail("ipa.txt", i+1, "expected an id and a transcription")
		}
		out[id] = ipa
	}
	return out, nil
}

func readModule(file, raw string) (*moduleFile, error) {
	mf := &moduleFile{name: file, guides: map[string][]*Guide{}}
	var cur *record
	var guide *Guide
	for i, line := range strings.Split(raw, "\n") {
		n := i + 1
		text := strings.TrimSpace(line)
		if text == "" {
			cur, guide = nil, nil
			continue
		}
		word, rest, _ := strings.Cut(text, " ")
		if strings.HasPrefix(line, " ") {
			var err error
			switch {
			case guide != nil:
				err = guide.set(word, rest)
			case cur != nil:
				err = cur.set(word, rest)
			default:
				err = fail(file, n, "indented line outside of a block")
			}
			if err != nil {
				return nil, fail(file, n, "%v", err)
			}
			continue
		}
		cur, guide = nil, nil
		if err := mf.open(word, rest, text, n, &cur, &guide); err != nil {
			return nil, err
		}
	}
	return mf, nil
}

func (mf *moduleFile) open(word, rest, text string, n int, cur **record, guide **Guide) error {
	switch word {
	case "module":
		f := fields(rest)
		if len(f) != 4 {
			return fail(mf.name, n, "module needs an id, two titles and a kind")
		}
		mf.module = &Module{ID: f[0], Title: Text{f[1], f[2]}}
		mf.kind = f[3]
	case "picture":
		mf.module.Picture = rest
	case "only":
		mf.only = strings.Fields(rest)
	case "about":
		if len(mf.lessons) > 0 {
			mf.lessons[len(mf.lessons)-1].about = pair(rest)
		} else {
			mf.module.About = pair(rest)
		}
	case "section":
		mf.section = pair(rest)
	case "lesson":
		f := fields(rest)
		l := &lessonRecord{title: Text{f[0], at(f, 1)}, kind: at(f, 2), section: mf.section}
		if l.kind == "" {
			l.kind = mf.kind
		}
		mf.lessons = append(mf.lessons, l)
	case "use":
		l := mf.lessons[len(mf.lessons)-1]
		for _, id := range strings.Fields(rest) {
			l.items = append(l.items, id)
		}
	case "say":
		f := fields(rest)
		if len(f) != 3 {
			return fail(mf.name, n, "say needs the words used and two meanings")
		}
		*cur = &record{key: f[0], text: Text{f[1], f[2]}, langs: map[string]*langRecord{}, line: n}
		mf.says = append(mf.says, *cur)
	case "guide":
		f := fields(rest)
		*guide = &Guide{Title: Text{f[1], at(f, 2)}}
		if (*guide).Title.Pt == "" {
			(*guide).Title.Pt = f[1]
		}
		mf.guides[f[0]] = append(mf.guides[f[0]], *guide)
	default:
		if len(mf.lessons) == 0 {
			return fail(mf.name, n, "entry before the first lesson")
		}
		last := len(mf.lessons) - 1
		l := mf.lessons[last]
		r := &record{langs: map[string]*langRecord{}, line: n, lesson: last}
		if word == "ask" {
			f := fields(rest)
			if len(f) != 3 {
				return fail(mf.name, n, "ask needs a key and two questions")
			}
			r.key, r.kind, r.ask = f[0], "question", &Question{Ask: Text{f[1], f[2]}}
		} else {
			f := fields(text)
			if len(f) < 3 || strings.Contains(f[0], " ") {
				return fail(mf.name, n, "entry needs a key and two meanings")
			}
			r.key, r.text, r.mark, r.kind = f[0], Text{f[1], f[2]}, at(f, 3), at(f, 4)
			if r.kind == "" {
				r.kind = l.kind
			}
		}
		l.items = append(l.items, mf.module.ID+"."+r.key)
		mf.records = append(mf.records, r)
		*cur = r
	}
	return nil
}

func (g *Guide) set(word, rest string) error {
	switch word {
	case "en":
		g.Body.En = rest
	case "pt":
		g.Body.Pt = rest
	default:
		return errUnknown(word)
	}
	return nil
}

type errUnknown string

func (e errUnknown) Error() string { return "unknown field " + string(e) }

func (r *record) set(word, rest string) error {
	if r.ask != nil {
		switch word {
		case "right":
			r.ask.Right = pair(rest)
		case "wrong":
			r.ask.Wrong = append(r.ask.Wrong, pair(rest))
		case "why":
			r.ask.Why = pair(rest)
		default:
			return errUnknown(word)
		}
		return nil
	}
	switch word {
	case "no":
		r.skip = strings.Fields(rest)
		return nil
	case "move":
		r.move = strings.Fields(rest)
		return nil
	}
	if len(word) < 2 || !slices.Contains(Codes, word[:2]) {
		return errUnknown(word)
	}
	l := r.langs[word[:2]]
	if l == nil {
		l = &langRecord{}
		r.langs[word[:2]] = l
	}
	switch word[2:] {
	case "":
		l.text = rest
	case "!":
		l.note = rest
	case "~":
		l.accept = rest
	case "=":
		l.gloss = rest
	case "+":
		l.uses = rest
	case "#":
		l.table = rest
	default:
		return errUnknown(word)
	}
	return nil
}

func readBelts(raw string) ([]*Belt, error) {
	var out []*Belt
	var b *Belt
	for i, line := range strings.Split(raw, "\n") {
		text := strings.TrimSpace(line)
		if text == "" {
			continue
		}
		word, rest, _ := strings.Cut(text, " ")
		nums := func() []int {
			var v []int
			for _, x := range strings.Fields(rest) {
				n, _ := strconv.Atoi(x)
				v = append(v, n)
			}
			return v
		}
		ids := func() []string {
			var v []string
			for _, x := range strings.Fields(rest) {
				if !strings.Contains(x, ".") {
					x = "judo." + x
				}
				v = append(v, Japanese+"."+x)
			}
			return v
		}
		switch word {
		case "belt":
			f := fields(rest)
			grade, err := strconv.Atoi(at(f, 3))
			if err != nil || len(f) != 5 {
				return nil, fail("belts.txt", i+1, "belt needs an id, two names, a grade and colors")
			}
			b = &Belt{ID: f[0], Name: Text{f[1], f[2]}, Grade: grade, Colors: strings.Fields(f[4])}
			out = append(out, b)
		case "throws":
			v := nums()
			b.Kyo, b.Throws = v[0], v[1]
		case "holds":
			b.Holds = nums()[0]
		case "groups":
			b.Groups = nums()[0]
		case "kyos":
			b.Kyos = nums()[0]
		case "ground":
			b.Ground = true
		case "series":
			b.Series = ids()
		case "enter":
			b.Enter = ids()
		case "prog":
			b.Program = append(b.Program, pair(rest))
		case "extra":
			b.Extra = append(b.Extra, pair(rest))
		default:
			return nil, fail("belts.txt", i+1, "unknown field %s", word)
		}
	}
	return out, nil
}
