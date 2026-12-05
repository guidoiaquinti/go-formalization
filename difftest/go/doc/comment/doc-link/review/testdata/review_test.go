package comment

import "testing"

func TestGoLeanDocLinkReview(t *testing.T) {
	var pkg, recv, name string
	var calls int
	d := &parseDoc{
		Parser: &Parser{LookupPackage: func(key string) (string, bool) {
			pkg = key
			calls++
			return "test.example/pkg", true
		}},
		lookupSym: func(receiver, symbol string) bool {
			recv, name = receiver, symbol
			calls++
			return true
		},
	}
	for _, boundary := range []struct{ before, after string }{
		{"(", "é"}, {"\xff", ")"}, {"(", "\r"},
	} {
		if got, ok := d.docLink("T.M", boundary.before, boundary.after); got != nil || ok || calls != 0 {
			t.Fatalf("rejected boundary %+v returned %v, %t with %d callbacks", boundary, got, ok, calls)
		}
	}
	got, ok := d.docLink("*T.M", "x（", "）y")
	if !ok || got == nil || got.ImportPath != "" || got.Recv != "T" || got.Name != "M" ||
		calls != 1 || recv != "T" || name != "M" {
		t.Fatalf("local method got %+v, %t; callback %q %q (%d calls)", got, ok, recv, name, calls)
	}
	got, ok = d.docLink("**T", "", "")
	if !ok || got == nil || got.ImportPath != "test.example/pkg" || got.Recv != "" || got.Name != "" ||
		calls != 2 || pkg != "*T" {
		t.Fatalf("double star got %+v, %t; package lookup %q (%d calls)", got, ok, pkg, calls)
	}
	got, ok = d.docLink("example.org/p.T.M", "", "")
	if !ok || got == nil || got.ImportPath != "example.org/p" || got.Recv != "T" || got.Name != "M" || calls != 2 {
		t.Fatalf("full import path got %+v, %t with %d callbacks", got, ok, calls)
	}
}
