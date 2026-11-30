package template

import (
	"testing"
	text "text/template"
)

func TestGoLeanComputeOutCtx(t *testing.T) {
	js := context{state: stateJS, element: elementScript}
	for _, tc := range []struct {
		name, body string
		start      context
		wantState  state
		wantJS     jsCtx
		wantError  ErrorCode
		retried    bool
	}{
		{"first", "1", js, stateJS, jsCtxDivOp, OK, false},
		{"missing", `{{template "missing"}}`, context{}, stateError, 0, ErrNoSuchTemplate, true},
		{"unresolved", `{{if .Tail}}{{template "t" .Tail}}{{end}}{{.Head}}",`, js, stateError, 0, ErrOutputContext, true},
		{"retry", `{{template "t"}}1`, js, stateJS, jsCtxDivOp, OK, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := Must(New("t").Parse(tc.body))
			name := tc.start.mangle("t")
			body := text.Must(text.New(name).Parse(tc.body))
			probe := makeEscaper(root.nameSpace)
			first, accepted := probe.escapeTemplateBody(tc.start, body)
			if accepted == tc.retried {
				t.Fatalf("first pass acceptance %t, want %t; context %v", accepted, !tc.retried, first)
			}
			e := makeEscaper(root.nameSpace)
			got := e.computeOutCtx(tc.start, body)
			if got.state != tc.wantState || got.jsCtx != tc.wantJS {
				t.Fatalf("context %v, want state %v and JS context %v", got, tc.wantState, tc.wantJS)
			}
			if tc.wantError == OK {
				if got.err != nil {
					t.Fatalf("unexpected error %v", got.err)
				}
			} else if got.err == nil || got.err.ErrorCode != tc.wantError {
				t.Fatalf("error %v, want code %d", got.err, tc.wantError)
			}
			if tc.wantError == ErrOutputContext &&
				(got.err.Node != body.Tree.Root || got.err.Line != 0 ||
					got.err.Description != "cannot compute output context for template "+name) {
				t.Fatalf("unexpected fallback diagnostic %+v", got.err)
			}
		})
	}
}
