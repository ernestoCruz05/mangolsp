package parse

import "strings"

type Kind int

const (
	Blank Kind = iota
	Comment
	Entry
	Invalid
)

type Line struct {
	Num      int
	Kind     Kind
	Key      string
	KeyStart int
	KeyEnd   int
	Value    string
	ValStart int
	ValEnd   int
	Text     string
}

func Parse(text string) []Line {
	raw := strings.Split(text, "\n")
	if n := len(raw); n > 0 && raw[n-1] == "" {
		raw = raw[:n-1]
	}
	lines := make([]Line, 0, len(raw))
	for i, l := range raw {
		ln := Line{Num: i, Text: l}
		switch {
		case l == "":
			ln.Kind = Blank
		case l[0] == '#':
			ln.Kind = Comment
		default:
			eq := strings.IndexByte(l, '=')
			if eq < 0 {
				ln.Kind = Invalid
			} else {
				ln.Kind = Entry
				ln.Key, ln.KeyStart, ln.KeyEnd = trimSpan(l, 0, eq)
				ln.Value, ln.ValStart, ln.ValEnd = trimSpan(l, eq+1, len(l))
			}
		}
		lines = append(lines, ln)
	}
	return lines
}

func trimSpan(s string, start, end int) (string, int, int) {
	from, to := start, end
	for from < to && isCSpace(s[from]) {
		from++
	}
	for to > from && isCSpace(s[to-1]) {
		to--
	}
	return s[from:to], from, to
}

func isCSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\v' || b == '\f'
}
