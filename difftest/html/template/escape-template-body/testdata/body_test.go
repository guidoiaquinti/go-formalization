package template

import (
	"testing"
	text "text/template"
)

func TestGoLeanEscapeTemplateBody(t *testing.T) {
	js := context{state: stateJS}
	for _, tc := range []struct {
		name, body string
		start      context
		state      state
		js         jsCtx
		accepted   bool
		keptCall   bool
	}{
		{"empty", "", context{}, stateText, jsCtxRegexp, true, false},
		{"nonrecursive", "1", js, stateJS, jsCtxDivOp, true, false},
		{"recursive match", `{{template "t"}}`, js, stateJS, jsCtxRegexp, true, true},
		{"recursive mismatch", `{{template "t"}}1`, js, stateJS, jsCtxDivOp, false, false},
		{"body error", `{{template "missing"}}`, context{}, stateError, jsCtxRegexp, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := Must(New("t").Parse(tc.body))
			name := tc.start.mangle("t")
			body := text.Must(text.New(name).Parse(tc.body))
			e := makeEscaper(root.nameSpace)
			e.output[name] = context{state: stateDead}
			got, accepted := e.escapeTemplateBody(tc.start, body)
			if got.state != tc.state || got.jsCtx != tc.js || accepted != tc.accepted {
				t.Fatalf("context %v, accepted %t, want %v/%v and %t", got, accepted, tc.state, tc.js, tc.accepted)
			}
			seeded, found := e.output[name]
			if !found || !seeded.eq(tc.start) || e.called[name] != tc.keptCall {
				t.Fatalf("cached assumption %v, found %t, calls %v", seeded, found, e.called)
			}
		})
	}
}
