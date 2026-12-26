package grammar

import "strings"

var cases = []string{"Nominative", "Accusative", "Genitive", "Dative", "Ablative"}

type noun struct {
	ending   string
	cut      string
	singular [5]string
	plural   [5]string
}

var (
	firstDecl  = noun{"ae", "ae", [5]string{"", "am", "ae", "ae", "ā"}, [5]string{"ae", "ās", "ārum", "īs", "īs"}}
	secondDecl = noun{"ī", "ī", [5]string{"", "um", "ī", "ō", "ō"}, [5]string{"ī", "ōs", "ōrum", "īs", "īs"}}
	thirdDecl  = noun{"is", "is", [5]string{"", "em", "is", "ī", "e"}, [5]string{"ēs", "ēs", "um", "ibus", "ibus"}}
	fourthDecl = noun{"ūs", "ūs", [5]string{"", "um", "ūs", "uī", "ū"}, [5]string{"ūs", "ūs", "uum", "ibus", "ibus"}}
	fifthDecl  = noun{"ēī", "ēī", [5]string{"", "em", "ēī", "ēī", "ē"}, [5]string{"ēs", "ēs", "ērum", "ēbus", "ēbus"}}
)

func declension(genitive string) (noun, bool) {
	for _, d := range []noun{fifthDecl, firstDecl, fourthDecl, thirdDecl, secondDecl} {
		if strings.HasSuffix(genitive, d.ending) {
			return d, true
		}
	}
	return noun{}, false
}

type LatinNoun struct {
	Nominative string
	Genitive   string
	Gender     string
	Plural     string
	PluralOnly bool
	Singular   bool
	Irregular  [][2]string
}

func (n LatinNoun) Decline() *Table {
	if strings.Contains(n.Nominative, " ") {
		return nil
	}
	if n.PluralOnly {
		return n.declinePlural()
	}
	d, ok := declension(n.Genitive)
	if !ok {
		return nil
	}
	stem := strings.TrimSuffix(n.Genitive, d.cut)
	var sing, plur [5]string
	for i := range cases {
		sing[i], plur[i] = stem+d.singular[i], stem+d.plural[i]
	}
	sing[0] = n.Nominative
	if n.Gender == "n" {
		sing[1] = sing[0]
		if d.ending == "ūs" {
			sing[3] = sing[0]
			plur[0] = stem + "ua"
		} else {
			plur[0] = stem + "a"
		}
		plur[1] = plur[0]
	}
	if n.Plural != "" {
		plur[2] = n.Plural
	}
	for _, x := range n.Irregular {
		where, name := &sing, x[0]
		if rest, ok := strings.CutPrefix(name, "plural "); ok {
			where, name = &plur, rest
		}
		for i, c := range cases {
			if strings.EqualFold(c, name) {
				where[i] = x[1]
			}
		}
	}
	t := &Table{Columns: []string{"Singular", "Plural"}}
	if n.Singular {
		t.Columns = t.Columns[:1]
	}
	for i, c := range cases {
		row := Row{Label: c, Cells: []Cell{{Text: sing[i]}}}
		if !n.Singular {
			row.Cells = append(row.Cells, Cell{Text: plur[i]})
		}
		t.Rows = append(t.Rows, row)
	}
	return t
}

func (n LatinNoun) declinePlural() *Table {
	var forms [5]string
	switch {
	case strings.HasSuffix(n.Genitive, "ōrum"):
		stem := strings.TrimSuffix(n.Genitive, "ōrum")
		forms = [5]string{n.Nominative, stem + "ōs", n.Genitive, stem + "īs", stem + "īs"}
	case strings.HasSuffix(n.Genitive, "um"):
		stem := strings.TrimSuffix(strings.TrimSuffix(n.Genitive, "um"), "i")
		forms = [5]string{n.Nominative, stem + "ēs", n.Genitive, stem + "ibus", stem + "ibus"}
	default:
		return nil
	}
	if n.Gender == "n" {
		forms[1] = forms[0]
	}
	t := &Table{Columns: []string{"Plural"}}
	for i, c := range cases {
		t.Rows = append(t.Rows, Row{Label: c, Cells: []Cell{{Text: forms[i]}}})
	}
	return t
}

var latinPersons = []string{"ego", "tū", "is, ea, id", "nōs", "vōs", "eī, eae, ea"}

func LatinPresent(forms []string) *Table {
	return present("Present", latinPersons, forms, func(_, f string) string { return f })
}
