package template

import (
	"runtime"
	"testing"
	texttemplate "text/template"
)

func lookupPanic(call func()) (result any) {
	defer func() { result = recover() }()
	call()
	return nil
}

func TestGoLeanEscaperLookup(t *testing.T) {
	for space := range 4 {
		for direct := range 2 {
			for derived := range 2 {
				root := New("root")
				var ns *nameSpace
				if space != 0 {
					ns = &nameSpace{set: map[string]*Template{}}
				}
				if space >= 2 {
					ns.set["root"] = root
				}
				if space == 3 {
					ns.set["other"] = root.New("other")
				}
				var want *texttemplate.Template
				e := makeEscaper(ns)
				if derived == 1 {
					want = texttemplate.New("derived")
					e.derived["query"] = want
				}
				if direct == 1 {
					want = texttemplate.Must(root.text.New("query").Parse("text"))
				}
				if space < 2 {
					cases := []func(){func() { e.arbitraryTemplate() }, func() { e.template("query") }}
					for _, call := range cases {
						got := lookupPanic(call)
						if space == 0 {
							if _, ok := got.(runtime.Error); !ok {
								t.Fatalf("nil namespace panic: %v", got)
							}
						} else if got != "no templates in name space" {
							t.Fatalf("empty namespace panic: %v", got)
						}
					}
					continue
				}
				member := e.arbitraryTemplate()
				if member != root && (space != 3 || member != ns.set["other"]) {
					t.Fatal("chosen template is not from namespace")
				}
				if got := e.template("query"); got != want {
					t.Fatalf("space %d direct %d derived %d: got %p, expected %p", space, direct, derived, got, want)
				}
			}
		}
	}
}
