package reflect_test

import (
	"reflect"
	"testing"
)

type stringReviewÉ struct{ Data byte }

var stringReviewPointer *stringReviewÉ

func TestGoLeanReviewTypeString(t *testing.T) {
	cases := []struct {
		typ  reflect.Type
		want string
	}{
		{reflect.TypeFor[stringReviewÉ](), "reflect_test.stringReviewÉ"},
		{reflect.TypeOf(stringReviewPointer), "*reflect_test.stringReviewÉ"},
		{reflect.TypeFor[**stringReviewÉ](), "**reflect_test.stringReviewÉ"},
		{reflect.StructOf([]reflect.StructField{{Name: "Δ", Type: reflect.TypeFor[uint8](), Tag: `wire:"star*"`}}),
			`struct { Δ uint8 "wire:\"star*\"" }`},
	}
	var neverRemove, alwaysRemove int
	for _, c := range cases {
		raw, marked, got := reflect.GoLeanRtypeString(c.typ)
		if got != c.want || raw == "" {
			t.Fatalf("%v: raw %q, got %q, want %q", c.typ, raw, got, c.want)
		}
		if marked && raw != "*"+c.want || !marked && raw != c.want {
			t.Fatalf("%v: raw %q, marked %t, display %q", c.typ, raw, marked, got)
		}
		if raw != c.want {
			neverRemove++
		}
		if raw[1:] != c.want {
			alwaysRemove++
		}
	}
	if neverRemove == 0 || alwaysRemove == 0 {
		t.Fatalf("missing mutation coverage: never remove %d, always remove %d", neverRemove, alwaysRemove)
	}
	t.Logf("%d cases passed; never remove disagreed on %d, always remove on %d", len(cases), neverRemove, alwaysRemove)
}
