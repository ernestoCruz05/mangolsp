package server

import (
	"fmt"
	"strconv"
	"strings"

	protocol "github.com/tliron/glsp/protocol_3_16"

	"github.com/ernestoCruz05/mangolsp/internal/db"
)

type protocolCompletionItem = protocol.CompletionItem

const modifierField = "${1:SUPER}"

const modifierHelp = "\n\nModifiers: `SUPER`, `CTRL`, `ALT`, `SHIFT`, `NONE`. Combine them with `+`, like `SUPER+SHIFT`."

type bindForm struct {
	lead   string
	middle []string
}

var bindForms = map[string]bindForm{
	"bind":        {middle: []string{"${2:KEY}"}},
	"mousebind":   {middle: []string{"${2:BUTTON}"}},
	"axisbind":    {middle: []string{"${2:DIRECTION}"}},
	"gesturebind": {middle: []string{"${2|up,down,left,right|}", "${3|3,4|}"}},
	"switchbind":  {lead: "${1|fold,unfold|}"},
}

var bindFormDocs = map[string]string{
	"bind":        "Bind a key combination to an action.",
	"bindl":       "Like `bind`, but also works while the screen is locked.",
	"binds":       "Like `bind`, but matches by keysym instead of keycode.",
	"bindr":       "Like `bind`, but triggers on key release instead of press.",
	"bindp":       "Like `bind`, but also passes the key event through to the client.",
	"mousebind":   "Bind a mouse button to an action.",
	"axisbind":    "Bind a scroll direction to an action.",
	"gesturebind": "Bind a touchpad gesture to an action.",
	"switchbind":  "Bind a lid open/close event to an action.",
}

func bindDoc(key string) string {
	doc := bindFormDocs[key]
	if doc == "" {
		return ""
	}
	if form, ok := bindForms[bindFormName(key)]; ok && form.lead == "" {
		doc += modifierHelp
	}
	return doc
}

func bindFormName(key string) string {
	if bindKeyRe.MatchString(key) {
		return "bind"
	}
	return key
}

var bindFormNames = []string{
	"bind", "bindl", "binds", "bindr", "bindp",
	"mousebind", "axisbind", "switchbind", "gesturebind",
}

func isBindForm(key string) bool {
	for _, n := range bindFormNames {
		if n == key {
			return true
		}
	}
	return false
}

func bindSnippetBody(key string, d *db.Database) string {
	form, ok := bindForms[bindFormName(key)]
	if !ok {
		return ""
	}
	if len(d.Actions) == 0 || !choiceSafe(d.Actions) {
		return ""
	}

	lead := form.lead
	if lead == "" {
		lead = modifierField
	}

	parts := make([]string, 0, len(form.middle)+2)
	parts = append(parts, lead)
	parts = append(parts, form.middle...)
	action := "${" + strconv.Itoa(len(parts)+1) + "|" + strings.Join(d.Actions, ",") + "|}"
	return strings.Join(append(parts, action), ",")
}

func Complete(text string, line, char int, d *db.Database, snippets bool) []protocol.CompletionItem {
	lines := strings.Split(text, "\n")
	if line < 0 || line >= len(lines) {
		return nil
	}
	l := lines[line]
	if char < 0 {
		char = 0
	}
	if char > len(l) {
		char = len(l)
	}
	prefix := l[:char]

	eq := strings.IndexByte(prefix, '=')
	if eq < 0 {
		return keyCompletions(l, d, snippets)
	}

	key := strings.TrimSpace(prefix[:eq])
	after := prefix[eq+1:]
	commas := strings.Count(after, ",")

	if f := BindActionField(key); f >= 0 && commas == f {
		return actionCompletions(d)
	}
	if opt := d.Option(key); opt != nil && opt.Type == "enum" && commas == 0 {
		return enumCompletions(opt)
	}
	return nil
}

func keyCompletions(fullLine string, d *db.Database, snippets bool) []protocol.CompletionItem {
	appendEq := !strings.Contains(fullLine, "=")
	specialNames := make([]string, 0, len(bindFormNames)+len(specialKeys))
	specialNames = append(specialNames, bindFormNames...)
	for _, k := range SpecialKeyNames() {
		if !isBindForm(k) {
			specialNames = append(specialNames, k)
		}
	}
	items := make([]protocol.CompletionItem, 0, len(d.Options)+len(specialNames))

	propKind := protocol.CompletionItemKindProperty
	kwKind := protocol.CompletionItemKindKeyword

	for i := range d.Options {
		opt := &d.Options[i]
		item := protocol.CompletionItem{Label: opt.Name, Kind: &propKind}
		detail := opt.Type
		if opt.Default != "" {
			detail = fmt.Sprintf("%s (default: %s)", opt.Type, opt.Default)
		}
		item.Detail = &detail
		if opt.Description != "" {
			item.Documentation = opt.Description
		}
		if appendEq {
			setInsert(&item, opt.Name, optionSnippetBody(opt, snippets))
		}
		items = append(items, item)
	}
	for _, k := range specialNames {
		item := protocol.CompletionItem{Label: k, Kind: &kwKind}
		if doc := bindDoc(k); doc != "" {
			item.Documentation = doc
		}
		if appendEq {
			body := ""
			if snippets {
				body = bindSnippetBody(k, d)
			}
			setInsert(&item, k, body)
		}
		items = append(items, item)
	}
	return items
}

func setInsert(item *protocol.CompletionItem, name, body string) {
	ins := name + "=" + body
	item.InsertText = &ins
	if body != "" {
		snip := protocol.InsertTextFormatSnippet
		item.InsertTextFormat = &snip
	}
}

func optionSnippetBody(opt *db.Option, snippets bool) string {
	if !snippets {
		return ""
	}
	switch opt.Type {
	case "enum":
		if len(opt.EnumValues) == 0 || !choiceSafe(opt.EnumValues) {
			return ""
		}
		return "${1|" + strings.Join(opt.EnumValues, ",") + "|}"
	case "float_array":
		if opt.ArrayLen <= 0 {
			return ""
		}
		stops := make([]string, opt.ArrayLen)
		for i := range stops {
			stops[i] = "${" + strconv.Itoa(i+1) + "}"
		}
		return strings.Join(stops, ",")
	}
	return ""
}

func choiceSafe(values []string) bool {
	for _, v := range values {
		if v == "" || strings.ContainsAny(v, ",|$}\\") {
			return false
		}
	}
	return true
}

func actionCompletions(d *db.Database) []protocol.CompletionItem {
	kind := protocol.CompletionItemKindFunction
	items := make([]protocol.CompletionItem, 0, len(d.Actions))
	for _, a := range d.Actions {
		items = append(items, protocol.CompletionItem{Label: a, Kind: &kind})
	}
	return items
}

func enumCompletions(opt *db.Option) []protocol.CompletionItem {
	kind := protocol.CompletionItemKindEnumMember
	items := make([]protocol.CompletionItem, 0, len(opt.EnumValues))
	for _, v := range opt.EnumValues {
		items = append(items, protocol.CompletionItem{Label: v, Kind: &kind})
	}
	return items
}
