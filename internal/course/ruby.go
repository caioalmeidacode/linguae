package course

import "strings"

type Ruby struct {
	Base string `json:"b"`
	Kana string `json:"k,omitempty"`
}

func ParseRuby(s string) []Ruby {
	var out []Ruby
	for s != "" {
		open := strings.IndexByte(s, '{')
		if open < 0 {
			return append(out, Ruby{Base: s})
		}
		if open > 0 {
			out = append(out, Ruby{Base: s[:open]})
		}
		end := strings.IndexByte(s, '}')
		base, kana, ok := strings.Cut(s[open+1:max(end, open+1)], ":")
		if end < open || !ok {
			return append(out, Ruby{Base: s[open:]})
		}
		out = append(out, Ruby{Base: base, Kana: kana})
		s = s[end+1:]
	}
	return out
}

func Surface(r []Ruby) string {
	var b strings.Builder
	for _, x := range r {
		b.WriteString(x.Base)
	}
	return b.String()
}

func Reading(r []Ruby) string {
	var b strings.Builder
	for _, x := range r {
		if x.Kana != "" {
			b.WriteString(x.Kana)
		} else {
			b.WriteString(x.Base)
		}
	}
	return b.String()
}
