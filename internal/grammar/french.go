package grammar

import "strings"

var frenchPersons = []string{"je", "tu", "il, elle, on", "nous", "vous", "ils, elles"}

func FrenchPresent(forms []string) *Table {
	return present("Present", frenchPersons, forms, func(p, f string) string {
		subject, _, _ := strings.Cut(p, ",")
		if subject == "je" && startsWithVowel(f) {
			return "j'" + f
		}
		return subject + " " + f
	})
}

func startsWithVowel(s string) bool {
	for _, r := range s {
		return strings.ContainsRune("aeiouyàâéèêëîïôûh", r)
	}
	return false
}
