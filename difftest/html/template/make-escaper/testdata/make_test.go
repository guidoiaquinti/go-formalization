package template

import (
	"testing"
	texttemplate "text/template"
)

func TestGoLeanMakeEscaper(t *testing.T) {
	checkBlank := func(e escaper, ns *nameSpace) {
		t.Helper()
		if e.ns != ns || e.rangeContext != nil {
			t.Fatal("namespace or range context differs")
		}
		if e.output == nil || e.derived == nil || e.called == nil || e.actionNodeEdits == nil || e.templateNodeEdits == nil || e.textNodeEdits == nil {
			t.Fatal("a map was not allocated")
		}
		if len(e.output)+len(e.derived)+len(e.called)+len(e.actionNodeEdits)+len(e.templateNodeEdits)+len(e.textNodeEdits) != 0 {
			t.Fatal("fresh escaper maps contain entries")
		}
	}
	for _, ns := range []*nameSpace{nil, new(nameSpace), new(nameSpace)} {
		a, b := makeEscaper(ns), makeEscaper(ns)
		checkBlank(a, ns)
		checkBlank(b, ns)
		a.output["a"] = context{}
		a.derived["a"] = texttemplate.New("a")
		a.called["a"] = true
		a.actionNodeEdits[nil] = []string{"a"}
		a.templateNodeEdits[nil] = "a"
		a.textNodeEdits[nil] = []byte("a")
		a.rangeContext = new(rangeContext)
		checkBlank(b, ns)
		checkBlank(makeEscaper(ns), ns)
	}
}
