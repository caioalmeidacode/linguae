package grammar

import "strings"

var thirdPerson = map[string]string{"have": "has", "be": "is"}

func split(verb string) (string, string) {
	head, rest, ok := strings.Cut(verb, " ")
	if ok {
		rest = " " + rest
	}
	return head, rest
}

func isVowel(b byte) bool { return strings.IndexByte("aeiou", b) >= 0 }

func endsInConsonantY(v string) bool {
	n := len(v)
	return n > 1 && v[n-1] == 'y' && !isVowel(v[n-2])
}

func oneSyllable(v string) bool {
	groups := 0
	for i := range v {
		if isVowel(v[i]) && (i == 0 || !isVowel(v[i-1])) {
			groups++
		}
	}
	return groups == 1
}

func ThirdPerson(verb string) string {
	v, rest := split(verb)
	if x, ok := thirdPerson[v]; ok {
		return x + rest
	}
	switch {
	case endsInConsonantY(v):
		return v[:len(v)-1] + "ies" + rest
	case strings.HasSuffix(v, "o"), strings.HasSuffix(v, "s"), strings.HasSuffix(v, "x"),
		strings.HasSuffix(v, "ch"), strings.HasSuffix(v, "sh"):
		return v + "es" + rest
	}
	return v + "s" + rest
}

func Gerund(verb string) string {
	v, rest := split(verb)
	n := len(v)
	switch {
	case strings.HasSuffix(v, "e") && !strings.HasSuffix(v, "ee"):
		v = v[:n-1]
	case oneSyllable(v) && n > 2 && !isVowel(v[n-1]) && strings.IndexByte("wxy", v[n-1]) < 0 && isVowel(v[n-2]) && !isVowel(v[n-3]):
		v += v[n-1:]
	}
	return v + "ing" + rest
}

func EnglishVerb(base, past, participle string) *Table {
	return &Table{Rows: []Row{
		{"He, she", []Cell{{Text: ThirdPerson(base)}}},
		{"Now", []Cell{{Text: Gerund(base)}}},
		{"Past", []Cell{{Text: past}}},
		{"Participle", []Cell{{Text: participle}}},
	}}
}
