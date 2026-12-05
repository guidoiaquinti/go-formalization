package types

import (
	"fmt"
	"go/token"
	. "internal/types/errors"
	"math"
	"testing"
)

func reviewArityCall(checker *Checker, pos token.Pos, name string, want, got int) (valid bool, panicValue any) {
	defer func() { panicValue = recover() }()
	return checker.validateTArgLen(pos, name, want, got), nil
}

func TestGoLeanTypeArgumentCountReview(t *testing.T) {
	fset := token.NewFileSet()
	fset.AddFile("previous.go", -1, 80)
	file := fset.AddFile("physical.go", -1, 90)
	file.AddLine(8)
	file.AddLineColumnInfo(8, "logical.go", 91, 4)
	pos := file.Pos(17)
	const name = "pkg.型"
	notEnough := fmt.Sprintf("not enough type arguments for type pkg.型: have 0, want %d", math.MaxInt)
	tooMany := fmt.Sprintf("too many type arguments for type pkg.型: have %d, want 0", math.MaxInt)

	var diagnostics []Error
	conf := Config{Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }}
	checker := NewChecker(&conf, fset, NewPackage("probe/typeargs", "fixture"), nil)
	for _, fixture := range []struct {
		checker   *Checker
		want, got int
		text      string
	}{
		{nil, math.MaxInt, math.MaxInt, ""},
		{checker, math.MaxInt, math.MaxInt, ""},
		{nil, math.MaxInt, 0, notEnough},
		{nil, 0, math.MaxInt, tooMany},
		{checker, math.MaxInt, 0, notEnough},
		{checker, 0, math.MaxInt, tooMany},
	} {
		before := len(diagnostics)
		valid, panicValue := reviewArityCall(fixture.checker, pos, name, fixture.want, fixture.got)
		if fixture.text == "" {
			if !valid || panicValue != nil || len(diagnostics) != before {
				t.Fatalf("equal counts: valid=%t panic=%v diagnostics=%v", valid, panicValue, diagnostics[before:])
			}
			continue
		}
		if valid {
			t.Fatal("mismatched counts were accepted")
		}
		if fixture.checker == nil {
			want := fmt.Sprintf("%d: %s", pos, fixture.text)
			if actual, ok := panicValue.(string); !ok || actual != want || len(diagnostics) != before {
				t.Fatalf("nil checker panic = %v, want %q; diagnostics=%v", panicValue, want, diagnostics[before:])
			}
			continue
		}
		if panicValue != nil || len(diagnostics) != before+1 {
			t.Fatalf("callback checker panic=%v diagnostics=%v", panicValue, diagnostics[before:])
		}
		d := diagnostics[before]
		if d.go116code != WrongTypeArgCount || d.Msg != fixture.text ||
			d.Pos != pos || d.go116start != pos || d.go116end != pos || d.Soft {
			t.Fatalf("diagnostic = %+v, want hard WrongTypeArgCount at %d with message %q", d, pos, fixture.text)
		}
	}
	if len(diagnostics) != 2 || checker.firstErr == nil {
		t.Fatalf("checker did not record two callback diagnostics and first error: %v / %v", diagnostics, checker.firstErr)
	}
}
