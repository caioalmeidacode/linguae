package grammar

import "strings"

type godan struct{ i, a, ta, te string }

var godanRows = map[string]godan{
	"う": {"い", "わ", "った", "って"},
	"く": {"き", "か", "いた", "いて"},
	"ぐ": {"ぎ", "が", "いだ", "いで"},
	"す": {"し", "さ", "した", "して"},
	"つ": {"ち", "た", "った", "って"},
	"ぬ": {"に", "な", "んだ", "んで"},
	"ぶ": {"び", "ば", "んだ", "んで"},
	"む": {"み", "ま", "んだ", "んで"},
	"る": {"り", "ら", "った", "って"},
}

func JapaneseVerb(word, kana, class string) *Table {
	rows := func(polite, negative, past, te [2]string) *Table {
		return &Table{Rows: []Row{
			{"Polite", []Cell{{polite[0], polite[1]}}},
			{"Polite, negative", []Cell{{strings.TrimSuffix(polite[0], "ます") + "ません", strings.TrimSuffix(polite[1], "ます") + "ません"}}},
			{"Polite, past", []Cell{{strings.TrimSuffix(polite[0], "ます") + "ました", strings.TrimSuffix(polite[1], "ます") + "ました"}}},
			{"Plain, negative", []Cell{{negative[0], negative[1]}}},
			{"Plain, past", []Cell{{past[0], past[1]}}},
			{"Te form", []Cell{{te[0], te[1]}}},
		}}
	}
	both := func(cut, end string) [2]string {
		return [2]string{strings.TrimSuffix(word, cut) + end, strings.TrimSuffix(kana, cut) + end}
	}
	switch class {
	case "v1":
		return rows(both("る", "ます"), both("る", "ない"), both("る", "た"), both("る", "て"))
	case "vs":
		return rows(both("する", "します"), both("する", "しない"), both("する", "した"), both("する", "して"))
	case "va":
		return rows(both("する", "します"), both("する", "さない"), both("する", "した"), both("する", "して"))
	case "vk":
		return rows([2]string{"来ます", "きます"}, [2]string{"来ない", "こない"}, [2]string{"来た", "きた"}, [2]string{"来て", "きて"})
	case "v5":
		last := []rune(kana)
		end := string(last[len(last)-1:])
		g, ok := godanRows[end]
		if !ok {
			return nil
		}
		if strings.HasSuffix(kana, "いく") {
			g.ta, g.te = "った", "って"
		}
		return rows(both(end, g.i+"ます"), both(end, g.a+"ない"), both(end, g.ta), both(end, g.te))
	}
	return nil
}

func JapaneseAdjective(word, kana string) *Table {
	if !strings.HasSuffix(word, "い") || !strings.HasSuffix(kana, "い") {
		return nil
	}
	w, k := strings.TrimSuffix(word, "い"), strings.TrimSuffix(kana, "い")
	form := func(label, end string) Row { return Row{label, []Cell{{w + end, k + end}}} }
	return &Table{Rows: []Row{form("Negative", "くない"), form("Past", "かった"), form("Adverb", "く"), form("Te form", "くて")}}
}
