package template

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"text/template/parse"
)

func TestGoLeanEscapeTemplate(t *testing.T) {
	for _, start := range []context{{state: stateText}, {state: stateJS}} {
		for _, end := range []state{stateText, stateJS, stateError} {
			for kind := range 3 {
				node := Must(New("root").Parse(`{{template "callee"}}`)).Tree.Root.Nodes[0].(*parse.TemplateNode)
				name := "callee"
				if start.state == stateJS {
					name = "callee$htmltemplate_stateJS"
				}
				want := context{state: end, element: elementScript, jsBraceDepth: []int{1, 2}}
				if end == stateError {
					want.err = &Error{Description: "cached"}
				}
				e := makeEscaper(nil)
				e.output[name] = want
				switch kind {
				case 0:
					e.templateNodeEdits = nil
				case 2:
					e.templateNodeEdits[node] = "old"
				}
				var got context
				panicValue := func() (value any) {
					defer func() { value = recover() }()
					got = e.escapeTemplate(start, node)
					return nil
				}()
				wantPanic := ""
				if start.state == stateJS {
					switch kind {
					case 0:
						wantPanic = "assignment to entry in nil map"
					case 2:
						wantPanic = "shared between templates"
					}
				}
				if (wantPanic == "" && panicValue != nil) ||
					(wantPanic != "" && !strings.Contains(fmt.Sprint(panicValue), wantPanic)) {
					t.Fatalf("start %v, end %v, slot %d: panic %v, want %q", start.state, end, kind, panicValue, wantPanic)
				}
				if wantPanic == "" && (!reflect.DeepEqual(got, want) || got.err != want.err) {
					t.Fatalf("start %v, slot %d: got %v, want %v", start.state, kind, got, want)
				}
				edit := ""
				if kind == 2 {
					edit = "old"
				} else if kind == 1 && start.state == stateJS {
					edit = name
				}
				if e.templateNodeEdits[node] != edit || !e.called[name] || node.Name != "callee" {
					t.Fatalf("start %v, slot %d: edit %q, called %v, node %q",
						start.state, kind, e.templateNodeEdits[node], e.called, node.Name)
				}
			}
		}
	}
}
