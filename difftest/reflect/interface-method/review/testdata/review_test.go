package reflect_test

import (
	"reflect"
	"testing"
)

type methodReviewForeign interface {
	reflect.Type
	Review(...uint16) string
	local(bool)
}

func TestGoLeanReviewInterfaceMethod(t *testing.T) {
	typ := reflect.TypeFor[methodReviewForeign]()
	wants := map[string]string{
		"Review":   "",
		"local":    "reflect_test",
		"common":   "reflect",
		"uncommon": "reflect",
	}
	expectedTypes := map[string]reflect.Type{
		"Review": reflect.TypeFor[func(...uint16) string](),
		"local":  reflect.TypeFor[func(bool)](),
	}
	var dropPath, ownerOnly int
	for i := range typ.NumMethod() {
		got := reflect.GoLeanInterfaceMethod(typ, i)
		want, selected := wants[got.Name]
		if !selected {
			continue
		}
		if got.PkgPath != want || got.Index != i || got.Func.IsValid() || got.Type == nil {
			t.Fatalf("method %d: %+v, want package %q and valid signature", i, got, want)
		}
		if signature := expectedTypes[got.Name]; signature != nil && got.Type != signature {
			t.Fatalf("%s: signature %v, want %v", got.Name, got.Type, signature)
		}
		if want != "" {
			dropPath++
			if want != "reflect_test" {
				ownerOnly++
			}
		}
		delete(wants, got.Name)
	}
	if len(wants) != 0 || dropPath != 3 || ownerOnly != 2 {
		t.Fatalf("missing=%v empty-path mismatches=%d owner-only mismatches=%d", wants, dropPath, ownerOnly)
	}
	for _, i := range []int{-1, typ.NumMethod()} {
		if got := reflect.GoLeanInterfaceMethod(typ, i); got != (reflect.Method{}) {
			t.Fatalf("out-of-range index %d: %+v", i, got)
		}
	}
	t.Logf("6 cases passed; empty path rejected on %d, always owner rejected on %d", dropPath, ownerOnly)
}
