package server

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	protocol "github.com/tliron/glsp/protocol_3_16"

	"github.com/ernestoCruz05/mangolsp/internal/db"
	"github.com/ernestoCruz05/mangolsp/internal/parse"
)

var bindKeyRe = regexp.MustCompile(`^bind[slrp]*$`)

var hexColorRe = regexp.MustCompile(`^(0[xX])?[0-9a-fA-F]{1,16}$`)

var specialKeys = map[string]bool{
	"mousebind": true, "axisbind": true, "switchbind": true,
	"windowrule": true, "monitorrule": true, "tagrule": true, "layerrule": true,
	"env": true, "exec": true, "exec-once": true,
	"source": true, "source-optional": true,
}

func SpecialKeyNames() []string {
	keys := make([]string, 0, len(specialKeys))
	for k := range specialKeys {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func BindActionField(key string) int {
	if bindKeyRe.MatchString(key) {
		return 2
	}
	if key == "gesturebind" {
		return 3
	}
	return -1
}

func IsSpecialKey(key string) bool {
	return specialKeys[key] || BindActionField(key) >= 0
}

func Diagnose(text string, d *db.Database) []protocol.Diagnostic {
	var diags []protocol.Diagnostic
	for _, ln := range parse.Parse(text) {
		switch ln.Kind {
		case parse.Blank, parse.Comment:
			continue
		case parse.Invalid:
			diags = append(diags, mkDiag(ln.Num, 0, len(ln.Text),
				protocol.DiagnosticSeverityError,
				"expected key=value (missing '=')"))
			continue
		}

		if IsSpecialKey(ln.Key) {
			if f := BindActionField(ln.Key); f >= 0 {
				diags = append(diags, checkBindAction(ln, f, d)...)
			}
			continue
		}

		opt := d.Option(ln.Key)
		if opt == nil {
			msg := fmt.Sprintf("unknown option %q", ln.Key)
			if s := Nearest(ln.Key, d); s != "" {
				msg += fmt.Sprintf(". Did you mean %q?", s)
			}
			diags = append(diags, mkDiag(ln.Num, ln.KeyStart, ln.KeyEnd,
				protocol.DiagnosticSeverityError, msg))
			continue
		}
		diags = append(diags, checkValue(ln, opt)...)
	}
	return diags
}

func checkBindAction(ln parse.Line, field int, d *db.Database) []protocol.Diagnostic {
	fields := strings.Split(ln.Value, ",")
	if len(fields) <= field {
		return nil
	}
	action := strings.TrimSpace(fields[field])
	if action == "" || d.IsAction(action) {
		return nil
	}
	off := ln.ValStart
	for i := 0; i < field; i++ {
		off += len(fields[i]) + 1
	}
	lead := len(fields[field]) - len(strings.TrimLeft(fields[field], " \t"))
	start := off + lead
	return []protocol.Diagnostic{mkDiag(ln.Num, start, start+len(action),
		protocol.DiagnosticSeverityError,
		fmt.Sprintf("unknown action %q", action))}
}

func checkValue(ln parse.Line, opt *db.Option) []protocol.Diagnostic {
	v := ln.Value
	if v == "" {
		return nil
	}
	valErr := func(format string, args ...any) []protocol.Diagnostic {
		return []protocol.Diagnostic{mkDiag(ln.Num, ln.ValStart, ln.ValEnd,
			protocol.DiagnosticSeverityError, fmt.Sprintf(format, args...))}
	}

	switch opt.Type {
	case "int":
		n, err := strconv.Atoi(v)
		if err != nil {
			return valErr("%s expects an integer", opt.Name)
		}
		return rangeCheck(ln, opt, float64(n))
	case "float":
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return valErr("%s expects a number", opt.Name)
		}
		return rangeCheck(ln, opt, f)
	case "color":
		if !hexColorRe.MatchString(v) {
			return valErr("%s expects a hex color like 0x7aa2f7ff", opt.Name)
		}
	case "enum":
		for _, e := range opt.EnumValues {
			if strings.EqualFold(v, e) {
				return nil
			}
		}
		return valErr("%s must be one of: %s", opt.Name, strings.Join(opt.EnumValues, ", "))
	case "float_array":
		parts := strings.Split(v, ",")
		if opt.ArrayLen > 0 && len(parts) != opt.ArrayLen {
			return valErr("%s expects %d comma-separated numbers", opt.Name, opt.ArrayLen)
		}
		for _, p := range parts {
			if _, err := strconv.ParseFloat(strings.TrimSpace(p), 64); err != nil {
				return valErr("%s expects numbers, got %q", opt.Name, strings.TrimSpace(p))
			}
		}
	}
	return nil
}

func rangeCheck(ln parse.Line, opt *db.Option, val float64) []protocol.Diagnostic {
	if opt.Range == nil || (val >= opt.Range.Min && val <= opt.Range.Max) {
		return nil
	}
	return []protocol.Diagnostic{mkDiag(ln.Num, ln.ValStart, ln.ValEnd,
		protocol.DiagnosticSeverityWarning,
		fmt.Sprintf("%s is outside %g to %g, so mango will clamp it", opt.Name,
			opt.Range.Min, opt.Range.Max))}
}

func mkDiag(line, start, end int, sev protocol.DiagnosticSeverity, msg string) protocol.Diagnostic {
	src := "mangolsp"
	return protocol.Diagnostic{
		Range: protocol.Range{
			Start: protocol.Position{Line: uint32(line), Character: uint32(start)},
			End:   protocol.Position{Line: uint32(line), Character: uint32(end)},
		},
		Severity: &sev,
		Source:   &src,
		Message:  msg,
	}
}

func Nearest(name string, d *db.Database) string {
	best, bestDist := "", 3
	for i := range d.Options {
		cand := d.Options[i].Name
		if dist := levenshtein(name, cand, bestDist); dist < bestDist {
			best, bestDist = cand, dist
		}
	}
	return best
}

func levenshtein(a, b string, cap int) int {
	if abs(len(a)-len(b)) >= cap {
		return cap
	}
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, min(cur[j-1]+1, prev[j-1]+cost))
		}
		prev, cur = cur, prev
	}
	if prev[len(b)] > cap {
		return cap
	}
	return prev[len(b)]
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
