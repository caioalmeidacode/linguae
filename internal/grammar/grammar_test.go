package grammar

import (
	"slices"
	"strings"
	"testing"
)

func column(t *Table, i int) string {
	var out []string
	for _, r := range t.Rows {
		out = append(out, r.Cells[i].Text)
	}
	return strings.Join(out, " ")
}

func TestLatinDeclensions(t *testing.T) {
	for _, c := range []struct {
		noun             LatinNoun
		singular, plural string
	}{
		{LatinNoun{Nominative: "lingua", Genitive: "linguae", Gender: "f"}, "lingua linguam linguae linguae linguā", "linguae linguās linguārum linguīs linguīs"},
		{LatinNoun{Nominative: "gladius", Genitive: "gladiī", Gender: "m"}, "gladius gladium gladiī gladiō gladiō", "gladiī gladiōs gladiōrum gladiīs gladiīs"},
		{LatinNoun{Nominative: "scūtum", Genitive: "scūtī", Gender: "n"}, "scūtum scūtum scūtī scūtō scūtō", "scūta scūta scūtōrum scūtīs scūtīs"},
		{LatinNoun{Nominative: "caput", Genitive: "capitis", Gender: "n"}, "caput caput capitis capitī capite", "capita capita capitum capitibus capitibus"},
		{LatinNoun{Nominative: "dēns", Genitive: "dentis", Gender: "m", Plural: "dentium"}, "dēns dentem dentis dentī dente", "dentēs dentēs dentium dentibus dentibus"},
		{LatinNoun{Nominative: "manus", Genitive: "manūs", Gender: "f"}, "manus manum manūs manuī manū", "manūs manūs manuum manibus manibus"},
		{LatinNoun{Nominative: "genū", Genitive: "genūs", Gender: "n"}, "genū genū genūs genū genū", "genua genua genuum genibus genibus"},
		{LatinNoun{Nominative: "diēs", Genitive: "diēī", Gender: "m"}, "diēs diem diēī diēī diē", "diēs diēs diērum diēbus diēbus"},
	} {
		table := c.noun.Decline()
		if table == nil {
			t.Fatalf("%s: no table", c.noun.Nominative)
		}
		if got := column(table, 0); got != c.singular {
			t.Errorf("%s singular: %s", c.noun.Nominative, got)
		}
		if got := column(table, 1); got != c.plural {
			t.Errorf("%s plural: %s", c.noun.Nominative, got)
		}
	}
}

func TestLatinExceptions(t *testing.T) {
	daughters := LatinNoun{Nominative: "fīlia", Genitive: "fīliae", Gender: "f", Irregular: [][2]string{{"plural dative", "fīliābus"}, {"plural ablative", "fīliābus"}}}
	if got := column(daughters.Decline(), 1); got != "fīliae fīliās fīliārum fīliābus fīliābus" {
		t.Error(got)
	}
	arms := LatinNoun{Nominative: "arma", Genitive: "armōrum", Gender: "n", PluralOnly: true}
	if got := column(arms.Decline(), 0); got != "arma arma armōrum armīs armīs" {
		t.Error(got)
	}
	blood := LatinNoun{Nominative: "sanguis", Genitive: "sanguinis", Gender: "m", Singular: true}
	if table := blood.Decline(); len(table.Columns) != 1 || len(table.Rows[0].Cells) != 1 {
		t.Error("a noun without plural shows one")
	}
	if (LatinNoun{Nominative: "avunculus māior", Genitive: "avunculī māiōris"}).Decline() != nil {
		t.Error("an expression was declined")
	}
}

func TestFrenchPresent(t *testing.T) {
	table := FrenchPresent([]string{"aime", "aimes", "aime", "aimons", "aimez", "aiment"})
	if got := column(table, 0); got != "j'aime tu aimes il aime nous aimons vous aimez ils aiment" {
		t.Error(got)
	}
	table = FrenchPresent([]string{"mange", "manges", "mange", "mangeons", "mangez", "mangent"})
	if got := table.Rows[0].Cells[0].Text; got != "je mange" {
		t.Error(got)
	}
	if FrenchPresent([]string{"mange"}) != nil {
		t.Error("an incomplete verb has a table")
	}
}

func TestEnglishVerbs(t *testing.T) {
	for verb, want := range map[string][2]string{
		"eat": {"eats", "eating"}, "write": {"writes", "writing"}, "run": {"runs", "running"},
		"study": {"studies", "studying"}, "play": {"plays", "playing"}, "watch": {"watches", "watching"},
		"listen": {"listens", "listening"}, "go": {"goes", "going"}, "have fun": {"has fun", "having fun"},
		"get up": {"gets up", "getting up"}, "see": {"sees", "seeing"}, "cook": {"cooks", "cooking"},
		"pay": {"pays", "paying"}, "sleep": {"sleeps", "sleeping"}, "sum": {"sums", "summing"},
	} {
		if got := [2]string{ThirdPerson(verb), Gerund(verb)}; got != want {
			t.Errorf("%s: %v", verb, got)
		}
	}
}

func TestJapaneseVerbs(t *testing.T) {
	for _, c := range []struct{ word, kana, class, want string }{
		{"食べる", "たべる", "v1", "食べます 食べません 食べました 食べない 食べた 食べて"},
		{"飲む", "のむ", "v5", "飲みます 飲みません 飲みました 飲まない 飲んだ 飲んで"},
		{"書く", "かく", "v5", "書きます 書きません 書きました 書かない 書いた 書いて"},
		{"行く", "いく", "v5", "行きます 行きません 行きました 行かない 行った 行って"},
		{"買う", "かう", "v5", "買います 買いません 買いました 買わない 買った 買って"},
		{"話す", "はなす", "v5", "話します 話しません 話しました 話さない 話した 話して"},
		{"勉強する", "べんきょうする", "vs", "勉強します 勉強しません 勉強しました 勉強しない 勉強した 勉強して"},
		{"愛する", "あいする", "va", "愛します 愛しません 愛しました 愛さない 愛した 愛して"},
		{"来る", "くる", "vk", "来ます 来ません 来ました 来ない 来た 来て"},
	} {
		if got := column(JapaneseVerb(c.word, c.kana, c.class), 0); got != c.want {
			t.Errorf("%s: %s", c.word, got)
		}
	}
	coming := JapaneseVerb("来る", "くる", "vk")
	if got := []string{coming.Rows[0].Cells[0].Kana, coming.Rows[3].Cells[0].Kana}; !slices.Equal(got, []string{"きます", "こない"}) {
		t.Error(got)
	}
}

func TestJapaneseAdjectives(t *testing.T) {
	if got := column(JapaneseAdjective("赤い", "あかい"), 0); got != "赤くない 赤かった 赤く 赤くて" {
		t.Error(got)
	}
	if JapaneseAdjective("緑", "みどり") != nil {
		t.Error("a noun was inflected")
	}
}
