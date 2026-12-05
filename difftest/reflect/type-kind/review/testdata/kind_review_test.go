package reflect_test

import (
	"reflect"
	"testing"
)

type KindReviewNamed struct{ X int }

func TestGoLeanRtypeKindReview(t *testing.T) {
	unnamed := reflect.TypeFor[struct{ X int }]()
	named := reflect.TypeFor[KindReviewNamed]()
	unnamedKind, unnamedFlags := reflect.GoLeanKindDescriptor(unnamed)
	namedKind, namedFlags := reflect.GoLeanKindDescriptor(named)
	if unnamed.Kind() != reflect.Struct || named.Kind() != reflect.Struct || unnamedKind != 25 || namedKind != 25 {
		t.Errorf("named and unnamed structs gave kinds %v/%v and stored bytes %d/%d",
			named.Kind(), unnamed.Kind(), namedKind, unnamedKind)
	}
	if namedFlags == unnamedFlags {
		t.Errorf("expected different descriptor flags for named and unnamed structs, both were %d", namedFlags)
	}
	for _, witness := range []struct {
		typ  reflect.Type
		want reflect.Kind
	}{
		{reflect.TypeFor[*KindReviewNamed](), reflect.Pointer},
		{reflect.TypeFor[[]KindReviewNamed](), reflect.Slice},
		{reflect.TypeFor[[0]KindReviewNamed](), reflect.Array},
	} {
		stored, _ := reflect.GoLeanKindDescriptor(witness.typ)
		if got := witness.typ.Kind(); got != witness.want || reflect.Kind(stored) != witness.want {
			t.Errorf("%v reported kind %v and stored byte %d, want %v", witness.typ, got, stored, witness.want)
		}
	}
}
