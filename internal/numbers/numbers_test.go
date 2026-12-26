package numbers

import "testing"

func TestSay(t *testing.T) {
	cases := []struct {
		lang string
		n    int
		want string
	}{
		{"en", 0, "zero"}, {"en", 13, "thirteen"}, {"en", 21, "twenty-one"}, {"en", 342, "three hundred forty-two"},
		{"en", 1000, "one thousand"}, {"en", 80017, "eighty thousand seventeen"}, {"en", 999999, "nine hundred ninety-nine thousand nine hundred ninety-nine"},
		{"fr", 21, "vingt et un"}, {"fr", 22, "vingt-deux"}, {"fr", 71, "soixante et onze"}, {"fr", 77, "soixante-dix-sept"},
		{"fr", 80, "quatre-vingts"}, {"fr", 81, "quatre-vingt-un"}, {"fr", 91, "quatre-vingt-onze"}, {"fr", 99, "quatre-vingt-dix-neuf"},
		{"fr", 100, "cent"}, {"fr", 200, "deux cents"}, {"fr", 201, "deux cent un"}, {"fr", 1789, "mille sept cent quatre-vingt-neuf"},
		{"fr", 80000, "quatre-vingt mille"}, {"fr", 200000, "deux cent mille"},
		{"la", 18, "duodēvīgintī"}, {"la", 28, "duodētrīgintā"}, {"la", 39, "ūndēquadrāgintā"}, {"la", 42, "quadrāgintā duo"},
		{"la", 98, "nōnāgintā octō"}, {"la", 100, "centum"}, {"la", 365, "trecentī sexāgintā quīnque"},
		{"la", 2000, "duo mīlia"}, {"la", 3000, "tria mīlia"}, {"la", 1492, "mīlle quadringentī nōnāgintā duo"}, {"la", 200000, "ducenta mīlia"},
		{"ja", 10, "十"}, {"ja", 21, "二十一"}, {"ja", 342, "三百四十二"}, {"ja", 1868, "千八百六十八"}, {"ja", 10000, "一万"}, {"ja", 120000, "十二万"},
	}
	for _, c := range cases {
		if got := Say(c.lang, c.n).Text; got != c.want {
			t.Errorf("%s %d: %q, want %q", c.lang, c.n, got, c.want)
		}
	}
}

func TestJapaneseReadings(t *testing.T) {
	cases := map[int]string{
		14: "じゅうよん", 300: "さんびゃく", 600: "ろっぴゃく", 888: "はっぴゃくはちじゅうはち", 3000: "さんぜん",
		8000: "はっせん", 10000: "いちまん", 11111: "いちまんせんひゃくじゅういち",
	}
	for n, want := range cases {
		if got := Say("ja", n).Kana; got != want {
			t.Errorf("%d: %q, want %q", n, got, want)
		}
	}
}

func TestRoman(t *testing.T) {
	cases := map[int]string{1: "I", 4: "IV", 9: "IX", 14: "XIV", 40: "XL", 90: "XC", 400: "CD", 1492: "MCDXCII", 2026: "MMXXVI", 3999: "MMMCMXCIX", 0: "", 4000: ""}
	for n, want := range cases {
		if got := Roman(n); got != want {
			t.Errorf("%d: %q, want %q", n, got, want)
		}
	}
}
