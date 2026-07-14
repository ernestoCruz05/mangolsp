package db

import (
	"encoding/json"
	"fmt"

	"github.com/BurntSushi/toml"
)

type Range struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

type Option struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	ArrayLen    int      `json:"arrayLen,omitempty"`
	EnumValues  []string `json:"enumValues,omitempty"`
	Range       *Range   `json:"range,omitempty"`
	Default     string   `json:"default,omitempty"`
	StructField string   `json:"structField,omitempty"`
	SourceLine  int      `json:"sourceLine,omitempty"`

	Description string `json:"-"`
	DocsURL     string `json:"-"`
	Deprecated  string `json:"-"`
}

type Database struct {
	MangoCommit string   `json:"mangoCommit"`
	Options     []Option `json:"options"`
	Actions     []string `json:"actions"`

	byName  map[string]*Option
	actions map[string]bool
}

type overlayEntry struct {
	Description string   `toml:"description"`
	DocsURL     string   `toml:"docsUrl"`
	Deprecated  string   `toml:"deprecated"`
	Default     string   `toml:"default"`
	EnumValues  []string `toml:"enumValues"`
	RangeMin    *float64 `toml:"rangeMin"`
	RangeMax    *float64 `toml:"rangeMax"`
}

type overlayFile struct {
	Options map[string]overlayEntry `toml:"options"`
}

func Load(optionsJSON, overlayTOML []byte) (*Database, error) {
	var d Database
	if err := json.Unmarshal(optionsJSON, &d); err != nil {
		return nil, fmt.Errorf("options.json: %w", err)
	}
	var ov overlayFile
	if err := toml.Unmarshal(overlayTOML, &ov); err != nil {
		return nil, fmt.Errorf("overlay.toml: %w", err)
	}

	d.Options = append(make([]Option, 0, len(d.Options)+len(ov.Options)), d.Options...)

	d.byName = make(map[string]*Option, len(d.Options))
	for i := range d.Options {
		d.byName[d.Options[i].Name] = &d.Options[i]
	}
	d.actions = make(map[string]bool, len(d.Actions))
	for _, a := range d.Actions {
		d.actions[a] = true
	}

	for name, e := range ov.Options {
		opt := d.byName[name]
		if opt == nil {
			d.Options = append(d.Options, Option{Name: name, Type: "unknown"})
			opt = &d.Options[len(d.Options)-1]
			d.byName[name] = opt
		}
		opt.Description = e.Description
		opt.DocsURL = e.DocsURL
		opt.Deprecated = e.Deprecated
		if e.Default != "" {
			opt.Default = e.Default
		}
		if len(e.EnumValues) > 0 {
			opt.EnumValues = e.EnumValues
			opt.Type = "enum"
		}
		if e.RangeMin != nil && e.RangeMax != nil {
			opt.Range = &Range{Min: *e.RangeMin, Max: *e.RangeMax}
		}
	}
	return &d, nil
}

func (d *Database) Option(name string) *Option { return d.byName[name] }
func (d *Database) IsAction(name string) bool  { return d.actions[name] }
