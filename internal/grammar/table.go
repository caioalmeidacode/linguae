package grammar

type Table struct {
	Title   string   `json:"title,omitempty"`
	Columns []string `json:"columns,omitempty"`
	Rows    []Row    `json:"rows"`
}

type Row struct {
	Label string `json:"label"`
	Cells []Cell `json:"cells"`
}

type Cell struct {
	Text string `json:"text"`
	Kana string `json:"kana,omitempty"`
}

func present(title string, persons, forms []string, join func(person, form string) string) *Table {
	if len(forms) != len(persons) {
		return nil
	}
	t := &Table{Title: title}
	for i, p := range persons {
		t.Rows = append(t.Rows, Row{Label: p, Cells: []Cell{{Text: join(p, forms[i])}}})
	}
	return t
}
