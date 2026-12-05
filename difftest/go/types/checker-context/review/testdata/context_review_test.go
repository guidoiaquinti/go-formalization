package types

import (
	"runtime"
	"testing"
)

func TestGoLeanReviewCheckerContext(t *testing.T) {
	probe := func(context func(*Checker) *Context) string {
		first, second := new(Checker), new(Checker)
		a, b := context(first), context(second)
		if a == nil || b == nil || a == b || a.typeMap == nil || a.originIDs == nil ||
			b.typeMap == nil || b.originIDs == nil {
			return "freshness or initialization"
		}
		if first.ctxt != a || second.ctxt != b {
			return "missing installation"
		}
		a.originIDs[Typ[String]] = 42
		a.typeMap["review"] = []ctxtEntry{{orig: Typ[String]}}
		if context(first) != a || context(second) != b ||
			a.originIDs[Typ[String]] != 42 || len(a.typeMap["review"]) != 1 ||
			len(b.originIDs) != 0 || len(b.typeMap) != 0 {
			return "reuse or state loss"
		}
		shared := &Checker{ctxt: a}
		if context(shared) != a || shared.ctxt != a || a.originIDs[Typ[String]] != 42 {
			return "supplied pointer changed"
		}
		zero := &Context{}
		if context(&Checker{ctxt: zero}) != zero || zero.typeMap != nil || zero.originIDs != nil || zero.nextID != 0 {
			return "supplied zero context initialized"
		}
		return ""
	}
	if issue := probe((*Checker).context); issue != "" {
		t.Fatal(issue)
	}
	if issue := probe(func(check *Checker) *Context {
		if check.ctxt == nil {
			return NewContext()
		}
		return check.ctxt
	}); issue != "missing installation" {
		t.Fatalf("no-store mutant diagnostic = %q", issue)
	}
	if issue := probe(func(check *Checker) *Context {
		check.ctxt = NewContext()
		return check.ctxt
	}); issue != "reuse or state loss" {
		t.Fatalf("always-allocate mutant diagnostic = %q", issue)
	}
	defer func() {
		if _, ok := recover().(runtime.Error); !ok {
			t.Fatal("typed nil checker did not panic")
		}
	}()
	(*Checker)(nil).context()
}
