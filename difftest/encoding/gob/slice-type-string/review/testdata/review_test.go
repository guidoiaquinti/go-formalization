package gob

import (
	"reflect"
	"testing"
)

type gobReviewSliceA []gobReviewSliceB
type gobReviewSliceB []gobReviewSliceC
type gobReviewSliceC []gobReviewSliceA

func TestGoLeanReviewSliceRevisit(t *testing.T) {
	typ := reflect.TypeFor[[]gobReviewSliceA]()
	info, err := getTypeInfo(userType(typ))
	if err != nil {
		t.Fatal(err)
	}
	slice, ok := info.id.gobType().(*sliceType)
	if !ok {
		t.Fatalf("unexpected descriptor %T", info.id.gobType())
	}
	for range 2 {
		if got, want := slice.string(), "[][][][]gobReviewSliceA"; got != want {
			t.Fatalf("nonadjacent revisit got %q, want %q", got, want)
		}
	}
}
