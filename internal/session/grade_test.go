package session

import (
	"testing"

	"linguae/internal/course"
)

func entry(t *testing.T, id string) *course.Entry {
	t.Helper()
	c, err := course.Load()
	if err != nil {
		t.Fatal(err)
	}
	e := c.Entry(id)
	if e == nil {
		t.Fatalf("no entry %s", id)
	}
	return e
}

func TestCheck(t *testing.T) {
	cases := []struct {
		id, given string
		right     bool
		slip      string
	}{
		{"la.body.head", "caput", true, ""},
		{"la.body.head", "Caput, capitis", true, ""},
		{"la.time.month", "mensis", true, ""},
		{"la.time.month", "mēnsis", true, ""},
		{"la.time.month", "mensus", true, slipTypo},
		{"la.time.month", "annus", false, ""},
		{"la.colors.black", "nigra", true, ""},
		{"la.colors.black", "ater", true, ""},
		{"fr.body.head", "la tête", true, ""},
		{"fr.body.head", "La tete", true, slipAccent},
		{"fr.body.head", "tête", true, slipArticle},
		{"fr.body.head", "le tête", false, ""},
		{"fr.body.eye", "l’œil", true, ""},
		{"fr.body.eye", "l'oeil", true, slipAccent},
		{"fr.numbers.n70", "soixante dix", true, ""},
		{"fr.colors.white", "blanche", true, ""},
		{"fr.greetings.please", "s'il te plaît", true, ""},
		{"fr.greetings.how-are-you", "comment allez vous", true, ""},
		{"en.actions.write", "to write", true, ""},
		{"en.actions.write", "wrote", false, ""},
		{"en.body.shoulder", "sholder", true, slipTypo},
		{"en.body.hand", "band", false, ""},
		{"en.greetings.you-are-welcome", "youre welcome", true, ""},
		{"ja.body.head", "atama", true, ""},
		{"ja.body.head", "あたま", true, ""},
		{"ja.body.head", "頭", true, ""},
		{"ja.body.head", "アタマ", true, ""},
		{"ja.body.head", "kao", false, ""},
		{"ja.family.mother", "okāsan", true, ""},
		{"ja.family.mother", "okaasan", true, ""},
		{"ja.family.mother", "okasan", true, slipLong},
		{"ja.time.today", "kyou", true, ""},
		{"ja.time.today", "kyo", true, slipLong},
		{"ja.food.beer", "bīru", true, ""},
		{"ja.food.beer", "biiru", true, ""},
		{"ja.greetings.hello", "konnichiwa", true, ""},
		{"ja.greetings.hello", "konnichiha", true, ""},
		{"ja.greetings.good-morning", "ohayou gozaimasu", true, ""},
		{"ja.greetings.good-morning", "ohayou", true, ""},
		{"ja.judo.o-soto-gari", "o-soto-gari", true, ""},
		{"ja.judo.o-soto-gari", "Osoto gari", true, ""},
		{"ja.judo.o-soto-gari", "ōsotogari", true, ""},
		{"ja.judo.o-soto-gari", "oosotogari", true, ""},
		{"ja.judo.o-soto-gari", "おおそとがり", true, ""},
		{"ja.judo.o-soto-gari", "ko-soto-gari", false, ""},
		{"ja.judo.senpai", "sempai", true, ""},
		{"ja.judo.zenpo-kaiten-ukemi", "zempo kaiten ukemi", true, ""},
		{"ja.judo.ko-uchi-gari", "kouchigari", true, ""},
		{"ja.numbers.n4", "shi", true, ""},
		{"ja.actions.study", "benkyō suru", true, ""},
		{"ja.actions.study", "benkyou suru", true, ""},
		{"ja.food.tea", "ocha", true, ""},
		{"ja.food.tea", "otya", true, ""},
		{"la.body.head", " ", false, ""},
	}
	for _, c := range cases {
		e := entry(t, c.id)
		all, _ := course.Load()
		v := check(e, c.given, newVocabulary(all.ModuleEntries(all.Module(e.Lang, e.Module))))
		if v.right != c.right || v.slip != c.slip {
			t.Errorf("%s %q: right %v slip %q, want %v %q", c.id, c.given, v.right, v.slip, c.right, c.slip)
		}
	}
	if check(entry(t, "la.time.month"), "mensus", nil).right {
		t.Error("a test accepts a typo")
	}
}
