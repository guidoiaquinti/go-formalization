package reflect_test

import (
	"reflect"
	"testing"
)

type methodByNameReview interface {
	reflect.Type
	common(uint16) string
	Étage()
}

func TestGoLeanReviewInterfaceMethodByName(t *testing.T) {
	typ := reflect.TypeFor[methodByNameReview]()
	var candidates []reflect.Method
	for i := range typ.NumMethod() {
		entry := typ.Method(i)
		if entry.Name == "common" {
			candidates = append(candidates, entry)
		}
	}
	if len(candidates) != 2 || candidates[0].PkgPath == candidates[1].PkgPath ||
		candidates[0].Type == candidates[1].Type {
		t.Fatalf("want two distinct same-spelled methods, got %+v", candidates)
	}
	got, ok := reflect.GoLeanInterfaceMethodByName(typ, "common")
	if !ok || got != candidates[0] || got == candidates[1] {
		t.Fatalf("common: %+v, %t; want first of %+v", got, ok, candidates)
	}
	got, ok = reflect.GoLeanInterfaceMethodByName(typ, "Étage")
	if !ok || got.Name != "Étage" || got.PkgPath != "" || got.Func.IsValid() ||
		got.Type != reflect.TypeFor[func()]() {
		t.Fatalf("Étage: %+v, %t", got, ok)
	}
	for _, query := range []string{"Étag", "étage", "common\x00"} {
		if got, ok := reflect.GoLeanInterfaceMethodByName(typ, query); ok || got != (reflect.Method{}) {
			t.Fatalf("%q: %+v, %t; want zero result", query, got, ok)
		}
	}
	if got, ok := reflect.GoLeanInterfaceMethodByName(nil, "common"); ok || got != (reflect.Method{}) {
		t.Fatalf("nil: %+v, %t; want zero result", got, ok)
	}
	t.Log("6 cases passed; choosing last or skipping hidden entries each disagrees on common")
}
