package server

import (
	"fmt"
	"strings"

	protocol "github.com/tliron/glsp/protocol_3_16"

	"github.com/ernestoCruz05/mangolsp/internal/db"
	"github.com/ernestoCruz05/mangolsp/internal/parse"
)

func Hover(text string, line, char int, d *db.Database) *protocol.Hover {
	for _, ln := range parse.Parse(text) {
		if ln.Num != line || ln.Kind != parse.Entry {
			continue
		}
		if char < ln.KeyStart || char >= ln.KeyEnd {
			return nil
		}
		opt := d.Option(ln.Key)
		if opt == nil {
			return nil
		}

		var b strings.Builder
		fmt.Fprintf(&b, "**%s** `%s`", opt.Name, opt.Type)
		if opt.Range != nil {
			fmt.Fprintf(&b, " (%g to %g)", opt.Range.Min, opt.Range.Max)
		}
		if opt.Default != "" {
			fmt.Fprintf(&b, ", default `%s`", opt.Default)
		}
		b.WriteString("\n")
		if len(opt.EnumValues) > 0 {
			fmt.Fprintf(&b, "\nValues: `%s`\n", strings.Join(opt.EnumValues, "`, `"))
		}
		if opt.Deprecated != "" {
			fmt.Fprintf(&b, "\n**Deprecated:** %s\n", opt.Deprecated)
		}
		if opt.Description != "" {
			fmt.Fprintf(&b, "\n%s\n", opt.Description)
		}
		if opt.DocsURL != "" {
			fmt.Fprintf(&b, "\n[Documentation](%s)\n", opt.DocsURL)
		}

		return &protocol.Hover{
			Contents: protocol.MarkupContent{
				Kind:  protocol.MarkupKindMarkdown,
				Value: b.String(),
			},
			Range: &protocol.Range{
				Start: protocol.Position{Line: uint32(ln.Num), Character: uint32(ln.KeyStart)},
				End:   protocol.Position{Line: uint32(ln.Num), Character: uint32(ln.KeyEnd)},
			},
		}
	}
	return nil
}
