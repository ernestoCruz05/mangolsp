package main

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/ernestoCruz05/mangolsp/internal/db"
)

type dbOption = db.Option

var SpecialKeys = map[string]bool{
	"bind": true, "mousebind": true, "axisbind": true, "switchbind": true,
	"gesturebind": true, "windowrule": true, "monitorrule": true,
	"tagrule": true, "layerrule": true,
	"env": true, "exec": true, "exec-once": true,
	"source": true, "source-optional": true,
}

var (
	keyRe           = regexp.MustCompile(`(?m)^\t(?:\} else )?if \(strcmp\(key, "([A-Za-z0-9_-]+)"\) == 0\) \{`)
	funcRe          = regexp.MustCompile(`strcmp\(func_name, "([A-Za-z0-9_-]+)"\) == 0`)
	fieldRe         = regexp.MustCompile(`config->([A-Za-z0-9_.]+)(?:\[[^\]]*\])?\s*=[^=]`)
	strFldRe        = regexp.MustCompile(`snprintf\(config->([A-Za-z0-9_.]+)`)
	strncpyFldRe    = regexp.MustCompile(`strncpy\(config->([A-Za-z0-9_.]+)`)
	clampRe         = regexp.MustCompile(`CLAMP_(?:INT|FLOAT)\([^,]+,\s*(-?[0-9.]+)f?,\s*(-?[0-9.]+)f?\)`)
	configStrdupRe  = regexp.MustCompile(`config->[A-Za-z0-9_.]+\s*=\s*strdup\(value\)`)
	arrayRe         = regexp.MustCompile(`parse_double_array\(value,\s*config->([A-Za-z0-9_.]+),\s*([0-9]+)\)`)
	defFnRe         = regexp.MustCompile(`(?s)void set_value_default\(\) \{(.*?)\n\}`)
	defRe           = regexp.MustCompile(`config\.([A-Za-z0-9_.]+)\s*=\s*([^;]+);`)
	overrideFnRe    = regexp.MustCompile(`(?s)void override_config\(void\) \{(.*?)\n\}`)
	overrideClampRe = regexp.MustCompile(`config\.([A-Za-z0-9_.]+)\s*=\s*CLAMP_(?:INT|FLOAT)\([^,]+,\s*(-?[0-9.]+)f?,\s*(-?[0-9.]+)f?\)`)
)

func matchBrace(src string, start int) int {
	depth := 1
	inString := false
	inChar := false
	for i := start; i < len(src); i++ {
		c := src[i]
		switch {
		case inString:
			if c == '\\' {
				i++
			} else if c == '"' {
				inString = false
			}
		case inChar:
			if c == '\\' {
				i++
			} else if c == '\'' {
				inChar = false
			}
		case c == '"':
			inString = true
		case c == '\'':
			inChar = true
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func Extract(src string) ([]db.Option, []string, error) {
	defaults := map[string]string{}
	if m := defFnRe.FindStringSubmatch(src); m != nil {
		for _, a := range defRe.FindAllStringSubmatch(m[1], -1) {
			defaults[a[1]] = strings.TrimSpace(a[2])
		}
	}

	overrideRanges := map[string]db.Range{}
	if m := overrideFnRe.FindStringSubmatch(src); m != nil {
		for _, a := range overrideClampRe.FindAllStringSubmatch(m[1], -1) {
			min, _ := strconv.ParseFloat(a[2], 64)
			max, _ := strconv.ParseFloat(a[3], 64)
			overrideRanges[a[1]] = db.Range{Min: min, Max: max}
		}
	}

	var opts []db.Option
	keyMatches := keyRe.FindAllStringSubmatchIndex(src, -1)
	for _, km := range keyMatches {
		name := src[km[2]:km[3]]
		if SpecialKeys[name] {
			continue
		}
		end := matchBrace(src, km[1])
		if end == -1 {
			end = len(src)
		}
		body := src[km[1]:end]
		opt := classify(name, body)
		opt.SourceLine = 1 + strings.Count(src[:km[0]], "\n")
		if opt.StructField != "" {
			if dflt, ok := defaults[opt.StructField]; ok {
				opt.Default = dflt
			}
			if opt.Range == nil {
				if r, ok := overrideRanges[opt.StructField]; ok {
					rCopy := r
					opt.Range = &rCopy
				}
			}
		}
		opts = append(opts, opt)
	}

	var actions []string
	seen := map[string]bool{}
	for _, m := range funcRe.FindAllStringSubmatch(src, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			actions = append(actions, m[1])
		}
	}
	return opts, actions, nil
}

func classify(name, body string) db.Option {
	opt := db.Option{Name: name, Type: "unknown"}

	if m := arrayRe.FindStringSubmatch(body); m != nil {
		opt.Type = "float_array"
		opt.StructField = m[1]
		opt.ArrayLen, _ = strconv.Atoi(m[2])
		return opt
	}

	switch {
	case strings.Contains(body, "parse_color(value)"):
		opt.Type = "color"
	case strings.Contains(body, "atof(value)"):
		opt.Type = "float"
	case strings.Contains(body, "atoi(value)"):
		opt.Type = "int"
	case strFldRe.MatchString(body) || strncpyFldRe.MatchString(body) || configStrdupRe.MatchString(body):
		opt.Type = "string"
	}

	if m := clampRe.FindStringSubmatch(body); m != nil {
		min, _ := strconv.ParseFloat(m[1], 64)
		max, _ := strconv.ParseFloat(m[2], 64)
		opt.Range = &db.Range{Min: min, Max: max}
	}

	if m := strFldRe.FindStringSubmatch(body); m != nil {
		opt.StructField = m[1]
	} else if m := strncpyFldRe.FindStringSubmatch(body); m != nil {
		opt.StructField = m[1]
	} else if m := fieldRe.FindStringSubmatch(body); m != nil {
		opt.StructField = m[1]
	}
	return opt
}
