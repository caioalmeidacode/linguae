package course

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

var syllables = map[string]string{
	"あ": "a", "い": "i", "う": "u", "え": "e", "お": "o",
	"か": "ka", "き": "ki", "く": "ku", "け": "ke", "こ": "ko",
	"さ": "sa", "し": "shi", "す": "su", "せ": "se", "そ": "so",
	"た": "ta", "ち": "chi", "つ": "tsu", "て": "te", "と": "to",
	"な": "na", "に": "ni", "ぬ": "nu", "ね": "ne", "の": "no",
	"は": "ha", "ひ": "hi", "ふ": "fu", "へ": "he", "ほ": "ho",
	"ま": "ma", "み": "mi", "む": "mu", "め": "me", "も": "mo",
	"や": "ya", "ゆ": "yu", "よ": "yo",
	"ら": "ra", "り": "ri", "る": "ru", "れ": "re", "ろ": "ro",
	"わ": "wa", "を": "o", "ん": "n",
	"が": "ga", "ぎ": "gi", "ぐ": "gu", "げ": "ge", "ご": "go",
	"ざ": "za", "じ": "ji", "ず": "zu", "ぜ": "ze", "ぞ": "zo",
	"だ": "da", "ぢ": "ji", "づ": "zu", "で": "de", "ど": "do",
	"ば": "ba", "び": "bi", "ぶ": "bu", "べ": "be", "ぼ": "bo",
	"ぱ": "pa", "ぴ": "pi", "ぷ": "pu", "ぺ": "pe", "ぽ": "po",
	"ぁ": "a", "ぃ": "i", "ぅ": "u", "ぇ": "e", "ぉ": "o", "ゔ": "vu",
	"きゃ": "kya", "きゅ": "kyu", "きょ": "kyo", "しゃ": "sha", "しゅ": "shu", "しょ": "sho",
	"ちゃ": "cha", "ちゅ": "chu", "ちょ": "cho", "にゃ": "nya", "にゅ": "nyu", "にょ": "nyo",
	"ひゃ": "hya", "ひゅ": "hyu", "ひょ": "hyo", "みゃ": "mya", "みゅ": "myu", "みょ": "myo",
	"りゃ": "rya", "りゅ": "ryu", "りょ": "ryo", "ぎゃ": "gya", "ぎゅ": "gyu", "ぎょ": "gyo",
	"じゃ": "ja", "じゅ": "ju", "じょ": "jo", "びゃ": "bya", "びゅ": "byu", "びょ": "byo",
	"ぴゃ": "pya", "ぴゅ": "pyu", "ぴょ": "pyo",
	"てぃ": "ti", "でぃ": "di", "ふぁ": "fa", "ふぃ": "fi", "ふぇ": "fe", "ふぉ": "fo",
	"うぃ": "wi", "うぇ": "we", "うぉ": "wo", "しぇ": "she", "じぇ": "je", "ちぇ": "che", "とぅ": "tu", "どぅ": "du",
}

var particles = map[string]string{"は": "wa", "へ": "e", "を": "o"}

var wholeWords = map[string]string{
	"こんにちは": "konnichiwa", "こんばんは": "konbanwa", "おもう": "omou", "カイオ": "Kaio",
}

var long = map[byte]string{'a': "ā", 'i': "ī", 'u': "ū", 'e': "ē", 'o': "ō"}

func Hiragana(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'ァ' && r <= 'ヶ' {
			return r - 0x60
		}
		return r
	}, s)
}

func Spell(kana string) string {
	runes := []rune(Hiragana(kana))
	var b strings.Builder
	var double, afterN bool
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case 'っ':
			double = true
			continue
		case 'ー':
			b.WriteByte('-')
			continue
		}
		part, ok := "", false
		if i+1 < len(runes) {
			if part, ok = syllables[string(runes[i:i+2])]; ok {
				i++
			}
		}
		if !ok {
			if part, ok = syllables[string(runes[i])]; !ok {
				b.WriteRune(runes[i])
				double, afterN = false, false
				continue
			}
		}
		if double {
			if strings.HasPrefix(part, "ch") {
				b.WriteByte('t')
			} else {
				b.WriteByte(part[0])
			}
		}
		if afterN && strings.IndexByte("aiueoy", part[0]) >= 0 {
			b.WriteByte('\'')
		}
		b.WriteString(part)
		double, afterN = false, part == "n"
	}
	return b.String()
}

func Romaji(kana string) string {
	if w, ok := wholeWords[kana]; ok {
		return w
	}
	s := Spell(kana)
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if l, ok := long[c]; ok && i+1 < len(s) {
			next := s[i+1]
			if next == '-' || (next == c && c != 'i') || (c == 'o' && next == 'u') {
				out.WriteString(l)
				i++
				continue
			}
		}
		out.WriteByte(c)
	}
	return out.String()
}

func phraseRomaji(words []string) string {
	marks := strings.NewReplacer("。", ".", "、", ",", "？", "?", "！", "!")
	var out []string
	for _, w := range words {
		core := strings.TrimRight(w, "。、？！…")
		r, ok := particles[core]
		if !ok || len(words) == 1 {
			r = Romaji(core)
		}
		out = append(out, r+marks.Replace(w[len(core):]))
	}
	return strings.Join(out, " ")
}

func sentenceRomaji(words []string) string {
	parts := strings.SplitAfter(phraseRomaji(words), ". ")
	for i, p := range parts {
		first, size := utf8.DecodeRuneInString(p)
		parts[i] = string(unicode.ToUpper(first)) + p[size:]
	}
	return strings.Join(parts, "")
}
