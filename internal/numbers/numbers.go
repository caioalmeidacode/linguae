package numbers

import "strings"

const Max = 999_999

type Word struct {
	Text   string
	Kana   string
	Accept []string
}

func Say(lang string, n int) Word {
	if n < 0 || n > Max {
		return Word{}
	}
	switch lang {
	case "la":
		return latin(n)
	case "fr":
		return Word{Text: french(n)}
	case "ja":
		return japanese(n)
	}
	return english(n)
}

var (
	englishSmall = strings.Fields("zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen")
	englishTens  = strings.Fields("- - twenty thirty forty fifty sixty seventy eighty ninety")
	frenchSmall  = strings.Fields("zéro un deux trois quatre cinq six sept huit neuf dix onze douze treize quatorze quinze seize dix-sept dix-huit dix-neuf")
	frenchTens   = strings.Fields("- - vingt trente quarante cinquante soixante")
	latinSmall   = strings.Fields("zērum ūnus duo trēs quattuor quīnque sex septem octō novem decem ūndecim duodecim tredecim quattuordecim quīndecim sēdecim septendecim duodēvīgintī ūndēvīgintī")
	latinTens    = strings.Fields("- - vīgintī trīgintā quadrāgintā quīnquāgintā sexāgintā septuāgintā octōgintā nōnāgintā centum")
	latinHundred = strings.Fields("- centum ducentī trecentī quadringentī quīngentī sescentī septingentī octingentī nōngentī")
)

func english(n int) Word {
	text := englishWords(n)
	w := Word{Text: text}
	if n > 100 && n%100 != 0 {
		w.Accept = append(w.Accept, strings.Replace(text, "hundred ", "hundred and ", -1))
		if n%1000 < 100 {
			w.Accept = append(w.Accept, strings.Replace(text, "thousand ", "thousand and ", 1))
		}
	}
	if strings.HasPrefix(text, "one hundred") || strings.HasPrefix(text, "one thousand") {
		w.Accept = append(w.Accept, "a"+strings.TrimPrefix(text, "one"))
	}
	return w
}

func englishWords(n int) string {
	switch {
	case n < 20:
		return englishSmall[n]
	case n < 100:
		return joined(englishTens[n/10], "-", n%10, englishWords)
	case n < 1000:
		return joined(englishSmall[n/100]+" hundred", " ", n%100, englishWords)
	}
	return joined(englishWords(n/1000)+" thousand", " ", n%1000, englishWords)
}

func joined(head, glue string, rest int, say func(int) string) string {
	if rest == 0 {
		return head
	}
	return head + glue + say(rest)
}

func french(n int) string {
	switch {
	case n < 20:
		return frenchSmall[n]
	case n < 70:
		switch n % 10 {
		case 0:
			return frenchTens[n/10]
		case 1:
			return frenchTens[n/10] + " et un"
		}
		return frenchTens[n/10] + "-" + frenchSmall[n%10]
	case n == 71:
		return "soixante et onze"
	case n < 80:
		return "soixante-" + frenchSmall[n-60]
	case n == 80:
		return "quatre-vingts"
	case n < 100:
		return "quatre-vingt-" + frenchSmall[n-80]
	case n < 1000:
		head := "cent"
		if n >= 200 {
			head = frenchSmall[n/100] + " cent"
			if n%100 == 0 {
				return head + "s"
			}
		}
		return joined(head, " ", n%100, french)
	case n < 2000:
		return joined("mille", " ", n%1000, french)
	}
	head := french(n / 1000)
	if n/1000%100 == 80 || (n/1000 >= 200 && n/1000%100 == 0) {
		head = strings.TrimSuffix(head, "s")
	}
	return joined(head+" mille", " ", n%1000, french)
}

func latin(n int) Word {
	forms := latinForms(n)
	return Word{Text: forms[0], Accept: forms[1:]}
}

func latinForms(n int) []string {
	switch {
	case n < 20:
		return []string{latinSmall[n]}
	case n <= 100:
		tens, unit := latinTens[n/10], n%10
		switch unit {
		case 0:
			return []string{tens}
		case 8, 9:
			if n < 98 {
				lead := map[int]string{8: "duodē", 9: "ūndē"}[unit]
				return []string{lead + latinTens[n/10+1], tens + " " + latinSmall[unit], latinSmall[unit] + " et " + tens}
			}
		}
		return []string{tens + " " + latinSmall[unit], latinSmall[unit] + " et " + tens}
	case n < 1000:
		return after(latinHundred[n/100], n%100)
	case n < 2000:
		return after("mīlle", n%1000)
	}
	thousands := latinForms(n / 1000)[0]
	if strings.HasSuffix(thousands, "trēs") {
		thousands = strings.TrimSuffix(thousands, "trēs") + "tria"
	}
	for _, x := range latinHundred[2:] {
		thousands = strings.Replace(thousands, x, strings.TrimSuffix(x, "ī")+"a", 1)
	}
	if strings.HasSuffix(thousands, " ūnus") {
		thousands = strings.TrimSuffix(thousands, "ūnus") + "ūnum"
	}
	return after(thousands+" mīlia", n%1000)
}

func after(head string, rest int) []string {
	if rest == 0 {
		return []string{head}
	}
	var out []string
	for _, f := range latinForms(rest) {
		out = append(out, head+" "+f)
	}
	for _, f := range latinForms(rest) {
		out = append(out, head+" et "+f)
	}
	return out
}

var (
	kanjiDigits = strings.Fields("零 一 二 三 四 五 六 七 八 九")
	kanaDigits  = strings.Fields("れい いち に さん よん ご ろく なな はち きゅう")
	kanaHundred = strings.Fields("- ひゃく にひゃく さんびゃく よんひゃく ごひゃく ろっぴゃく ななひゃく はっぴゃく きゅうひゃく")
	kanaMille   = strings.Fields("- せん にせん さんぜん よんせん ごせん ろくせん ななせん はっせん きゅうせん")
	otherKana   = map[int]string{4: "し", 7: "しち", 9: "く"}
)

func japanese(n int) Word {
	if n == 0 {
		return Word{Text: "零", Kana: "れい", Accept: []string{"ゼロ", "まる"}}
	}
	var text, kana string
	if n >= 10_000 {
		text, kana = belowMan(n / 10_000)
		text, kana = text+"万", kana+"まん"
	}
	t, k := belowMan(n % 10_000)
	w := Word{Text: text + t, Kana: kana + k}
	if other, ok := otherKana[n%10]; ok {
		w.Accept = []string{strings.TrimSuffix(w.Kana, kanaDigits[n%10]) + other}
	}
	return w
}

func belowMan(n int) (string, string) {
	var text, kana string
	add := func(digit int, unit string, readings []string) {
		if digit == 0 {
			return
		}
		if digit > 1 {
			text += kanjiDigits[digit]
		}
		text += unit
		kana += readings[digit]
	}
	add(n/1000, "千", kanaMille)
	add(n/100%10, "百", kanaHundred)
	if d := n / 10 % 10; d > 0 {
		if d > 1 {
			text += kanjiDigits[d]
			kana += kanaDigits[d]
		}
		text += "十"
		kana += "じゅう"
	}
	if d := n % 10; d > 0 {
		text += kanjiDigits[d]
		kana += kanaDigits[d]
	}
	return text, kana
}

var romans = []struct {
	value int
	sign  string
}{
	{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"}, {100, "C"}, {90, "XC"},
	{50, "L"}, {40, "XL"}, {10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
}

func Roman(n int) string {
	if n <= 0 || n >= 4000 {
		return ""
	}
	var b strings.Builder
	for _, r := range romans {
		for n >= r.value {
			b.WriteString(r.sign)
			n -= r.value
		}
	}
	return b.String()
}
