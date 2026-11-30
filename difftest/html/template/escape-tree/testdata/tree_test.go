package template

import (
	"reflect"
	"testing"
	text "text/template"
	"text/template/parse"
)

func TestGoLeanEscapeTree(t *testing.T) {
	for _, start := range []state{stateText, stateJS} {
		for mode := range 5 {
			root := Must(New("root").Parse("root"))
			var original *Template
			if mode == 2 {
				root.New("callee")
			} else if mode >= 3 {
				original = Must(root.New("callee").Parse(" "))
			}
			e := makeEscaper(root.nameSpace)
			key := "callee"
			if start == stateJS {
				key = "callee$htmltemplate_stateJS"
			}
			cached := context{state: stateError, err: &Error{Description: "cached"}}
			if mode == 0 {
				e.output[key] = cached
			}
			var previous *text.Template
			if mode == 4 && start == stateJS {
				previous = text.Must(text.New(key).Parse("'"))
				e.derived[key] = previous
			}
			node := &parse.TemplateNode{}
			out, name := e.escapeTree(context{state: start}, node, "callee", 17)
			if name != key || !e.called[key] {
				t.Fatalf("start %v, fixture %d: name %q, calls %v", start, mode, name, e.called)
			}
			switch mode {
			case 0:
				if !reflect.DeepEqual(out, cached) || out.err != cached.err {
					t.Fatalf("cache: got %v, want %v", out, cached)
				}
			case 1, 2:
				want := []string{"no such template \"callee\"", "\"callee\" is an incomplete or empty template"}[mode-1]
				if out.state != stateError || out.err == nil || out.err.Description != want ||
					out.err.ErrorCode != ErrNoSuchTemplate || out.err.Line != 17 || out.err.Node != node {
					t.Fatalf("start %v, fixture %d: unexpected diagnostic %v", start, mode, out.err)
				}
			default:
				wantState := start
				if previous != nil {
					wantState = stateJSSqStr
				}
				if out.state != wantState || out.err != nil {
					t.Fatalf("start %v, fixture %d: unexpected output %v", start, mode, out)
				}
			}
			switch {
			case previous != nil:
				if e.derived[key] != previous {
					t.Fatal("derived tree was replaced")
				}
			case mode == 3 && start == stateJS:
				derived := e.derived[key]
				if derived == nil || derived.Tree.Root == original.Tree.Root ||
					derived.Tree.Root.String() != original.Tree.Root.String() {
					t.Fatal("missing or incorrect derived copy")
				}
			default:
				if len(e.derived) != 0 {
					t.Fatalf("unexpected derived trees: %v", e.derived)
				}
			}
		}
	}
}
