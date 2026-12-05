package doc

import (
	"go/ast"
	"reflect"
	"testing"
)

func TestGoLeanMethodSetAddReview(t *testing.T) {
	key := "method\x00\xff"
	decl := &ast.FuncDecl{}
	other := &Func{Name: "other"}
	methods := methodSet{key: nil, "other": other}
	first := &Func{Name: key, Level: 2, Decl: decl, Doc: "first"}
	methods.add(first)
	if methods[key] != first {
		t.Fatal("present nil entry did not accept the incoming pointer")
	}
	methods.add(&Func{Name: key, Level: 3, Decl: decl})
	if methods[key] != first {
		t.Fatal("less prominent method changed the entry")
	}
	methods.add(first)
	conflict := methods[key]
	if conflict == nil || conflict == first || !reflect.DeepEqual(conflict, &Func{Name: key, Level: 2}) {
		t.Fatalf("same-level addition did not create an exact conflict marker: %+v", conflict)
	}
	replacement := &Func{Name: key, Level: 1, Decl: decl}
	methods.add(replacement)
	if methods[key] != replacement || methods["other"] != other {
		t.Fatal("replacement failed or unrelated entry changed")
	}
}
