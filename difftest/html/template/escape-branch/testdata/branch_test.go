package template

import (
	"strings"
	"testing"
	"text/template/parse"
)

func TestGoLeanEscapeBranch(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		start        context
		code         ErrorCode
		prefix       string
	}{
		{"if", `{{if .}}<script>{{end}}`, context{}, ErrBranchEnd, "{{if}}"},
		{"with", `{{with .}}left{{else}}right{{end}}`, context{}, OK, ""},
		{"range", `{{range .}}{{break}}{{end}}`, context{}, OK, ""},
		{"range", `{{range .}}{{template "missing"}}{{end}}`, context{}, ErrNoSuchTemplate, "no such template"},
		{"range", "\n{{range .}}'{{end}}", context{state: stateJS, element: elementScript}, ErrBranchEnd, "on range loop re-entry:"},
	} {
		root := Must(New("root").Parse(tc.source))
		node := root.Tree.Root.Nodes[len(root.Tree.Root.Nodes)-1]
		var branch *parse.BranchNode
		switch n := node.(type) {
		case *parse.IfNode:
			branch = &n.BranchNode
		case *parse.WithNode:
			branch = &n.BranchNode
		case *parse.RangeNode:
			branch = &n.BranchNode
		}
		e := makeEscaper(root.nameSpace)
		outer := new(rangeContext)
		e.rangeContext = outer
		got := e.escapeBranch(tc.start, branch, tc.name)
		if e.rangeContext != outer || len(outer.breaks)+len(outer.continues) != 0 {
			t.Fatalf("%q: range frame not restored", tc.source)
		}
		if tc.code == OK {
			if !got.eq(tc.start) {
				t.Fatalf("%q: context %v, want %v", tc.source, got, tc.start)
			}
		} else if got.state != stateError || got.err == nil || got.err.ErrorCode != tc.code ||
			!strings.HasPrefix(got.err.Description, tc.prefix) ||
			(strings.HasPrefix(tc.prefix, "on range") && got.err.Line != branch.Line) {
			t.Fatalf("%q: unexpected diagnostic %v", tc.source, got.err)
		}
	}
}
