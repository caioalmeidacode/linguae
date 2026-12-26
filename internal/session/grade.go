package session

import (
	"strings"
	"unicode"

	"linguae/internal/course"
)

type verdict struct {
	right bool
	slip  string
}

const (
	slipAccent  = "accent"
	slipArticle = "article"
	slipLong    = "long"
	slipTypo    = "typo"
	slipOrder   = "order"
)

var folds = map[rune]string{
	'à': "a", 'â': "a", 'ä': "a", 'á': "a", 'ã': "a", 'ā': "a",
	'é': "e", 'è': "e", 'ê': "e", 'ë': "e", 'ē': "e",
	'î': "i", 'ï': "i", 'í': "i", 'ī': "i",
	'ô': "o", 'ö': "o", 'ó': "o", 'õ': "o", 'ō': "o",
	'ù': "u", 'û': "u", 'ü': "u", 'ú': "u", 'ū': "u",
	'ÿ': "y", 'ȳ': "y", 'ç': "c", 'œ': "oe", 'æ': "ae",
}

var macronVowels = map[rune]rune{'ā': 'a', 'ē': 'e', 'ī': 'i', 'ō': 'o', 'ū': 'u', 'ȳ': 'y'}

func tidy(s string) string {
	s = strings.ToLower(strings.ReplaceAll(s, "’", "'"))
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(".,;:!?…\"«»()", r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func plain(s string) string {
	return strings.NewReplacer("-", "", "'", "", " ", "").Replace(s)
}

func fold(s string) string {
	var b strings.Builder
	for _, r := range s {
		if f, ok := folds[r]; ok {
			b.WriteString(f)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func dropMacrons(s string) string {
	return strings.Map(func(r rune) rune {
		if m, ok := macronVowels[r]; ok {
			return m
		}
		return r
	}, s)
}

func answers(e *course.Entry) []string {
	out := []string{e.Word}
	if e.Lang != course.English || e.Kind != "verb" {
		if len(e.Forms) > 0 {
			out = append(out, e.Word+", "+strings.Join(e.Forms, ", "))
		}
		if e.Lang == course.French || e.Kind == "adj" || e.Kind == "pron" || e.Kind == "num" {
			out = append(out, e.Forms...)
		}
	}
	return append(out, e.Accept...)
}

type vocabulary map[string]bool

func newVocabulary(entries []*course.Entry) vocabulary {
	v := vocabulary{}
	for _, e := range entries {
		if e.Lang == course.Japanese {
			v[short(romajiKey(e.Romaji))] = true
			continue
		}
		for _, f := range append([]string{e.Word}, e.Forms...) {
			v[bare(f)] = true
		}
		if e.Table != nil {
			for _, r := range e.Table.Rows {
				for _, c := range r.Cells {
					v[bare(c.Text)] = true
				}
			}
		}
	}
	return v
}

func bare(s string) string { return plain(fold(tidy(s))) }

func check(e *course.Entry, given string, known vocabulary) verdict {
	if tidy(given) == "" {
		return verdict{}
	}
	if e.Lang == course.Japanese {
		return checkJapanese(e, given, known)
	}
	return checkLatinScript(e.Lang, answers(e), given, known)
}

func checkLatinScript(lang string, wanted []string, given string, known vocabulary) verdict {
	g := tidy(given)
	if lang == course.English {
		g = strings.TrimPrefix(g, "to ")
	}
	if lang == course.Latin {
		g = dropMacrons(g)
	}
	best := verdict{}
	for _, w := range wanted {
		w = tidy(w)
		if lang == course.Latin {
			w = dropMacrons(w)
		}
		if plain(g) == plain(w) {
			return verdict{right: true}
		}
		if plain(fold(g)) == plain(fold(w)) {
			best = verdict{true, slipAccent}
			continue
		}
		if best.right {
			continue
		}
		if lang == course.French {
			article, noun := splitArticle(w)
			given, rest := splitArticle(g)
			if article != "" && plain(fold(noun)) == plain(fold(rest)) {
				if given == "" {
					best = verdict{true, slipArticle}
				}
				continue
			}
		}
		if known != nil && !known[bare(g)] && len([]rune(w)) >= 5 && distance(fold(g), fold(w)) == 1 {
			best = verdict{true, slipTypo}
		}
	}
	return best
}

func splitArticle(s string) (string, string) {
	for _, a := range []string{"l'", "le ", "la ", "les ", "un ", "une "} {
		if rest, ok := strings.CutPrefix(s, a); ok {
			return a, rest
		}
	}
	return "", s
}

func checkJapanese(e *course.Entry, given string, known vocabulary) verdict {
	kana := map[string]bool{}
	for _, a := range append([]string{e.Word, e.Kana}, e.Accept...) {
		if plain(tidy(given)) == plain(tidy(a)) {
			return verdict{right: true}
		}
		if isKana(a) {
			kana[a] = true
		}
	}
	if !isRomaji(given) {
		for a := range kana {
			if course.Hiragana(plain(tidy(given))) == course.Hiragana(plain(tidy(a))) {
				return verdict{right: true}
			}
		}
		return verdict{}
	}
	g := romajiKey(given)
	best := verdict{}
	for a := range kana {
		r := course.Romaji(plain(tidy(a)))
		if a == e.Kana && e.Romaji != "" {
			r = e.Romaji
		}
		strict := romajiKey(r)
		wapuro := romajiKey(course.Spell(plain(tidy(a))))
		if g == strict || g == wapuro {
			return verdict{right: true}
		}
		if short(g) == short(strict) || short(g) == short(wapuro) {
			if e.Module == "judo" {
				return verdict{right: true}
			}
			best = verdict{true, slipLong}
		} else if !best.right && known != nil && !known[short(g)] && len(strict) >= 5 && distance(short(g), short(strict)) == 1 {
			best = verdict{true, slipTypo}
		}
	}
	return best
}

func isKana(s string) bool {
	for _, r := range s {
		if !unicode.In(r, unicode.Hiragana, unicode.Katakana) && r != 'ー' && r != '…' {
			return false
		}
	}
	return s != ""
}

func isRomaji(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) {
			return false
		}
	}
	return true
}

var romajiSpellings = strings.NewReplacer(
	"ā", "aa", "ī", "ii", "ū", "uu", "ē", "ee", "ō", "ou", "â", "aa", "î", "ii", "û", "uu", "ê", "ee", "ô", "ou",
	"sya", "sha", "syu", "shu", "syo", "sho", "tya", "cha", "tyu", "chu", "tyo", "cho", "zya", "ja", "zyu", "ju", "zyo", "jo",
	"jya", "ja", "jyu", "ju", "jyo", "jo", "tch", "cch",
)

func romajiKey(s string) string {
	s = romajiSpellings.Replace(plain(tidy(s)))
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		rest := s[i:]
		switch {
		case strings.HasPrefix(rest, "tsu"):
			b.WriteString("tsu")
			i += 2
		case strings.HasPrefix(rest, "tu"):
			b.WriteString("tsu")
			i++
		case strings.HasPrefix(rest, "ti"):
			b.WriteString("chi")
			i++
		case strings.HasPrefix(rest, "si"):
			b.WriteString("shi")
			i++
		case strings.HasPrefix(rest, "zi"):
			b.WriteString("ji")
			i++
		case strings.HasPrefix(rest, "hu") && (i == 0 || (s[i-1] != 'c' && s[i-1] != 's')):
			b.WriteString("fu")
			i++
		case strings.HasPrefix(rest, "wo"):
			b.WriteString("o")
			i++
		case rest[0] == 'm' && len(rest) > 1 && strings.IndexByte("bpm", rest[1]) >= 0:
			b.WriteByte('n')
		default:
			b.WriteByte(rest[0])
		}
	}
	return b.String()
}

var shorten = strings.NewReplacer("ou", "o", "oo", "o", "uu", "u", "aa", "a", "ee", "e", "ii", "i")

func short(s string) string { return shorten.Replace(s) }

func distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	if d := len(x) - len(y); d > 1 || d < -1 {
		return 2
	}
	row := make([]int, len(y)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(x); i++ {
		diag := row[0]
		row[0] = i
		for j := 1; j <= len(y); j++ {
			cost := diag
			if x[i-1] != y[j-1] {
				cost = 1 + min(diag, row[j], row[j-1])
			}
			diag, row[j] = row[j], cost
		}
	}
	return row[len(y)]
}
