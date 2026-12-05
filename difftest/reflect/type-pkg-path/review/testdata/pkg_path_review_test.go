package reflect_test

import (
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"testing"
)

type reviewNumber = json.Number
type reviewGenerator struct{ *rand.PCG }

func TestGoLeanRtypePkgPathReview(t *testing.T) {
	unnamedWithMethod := reflect.TypeFor[struct{ reviewGenerator }]()
	if named, present, _ := reflect.GoLeanPkgPathMetadata(unnamedWithMethod); named || !present {
		t.Errorf("embedded-method type metadata named=%t present=%t, want false and true", named, present)
	}
	for _, witness := range []struct {
		typ  reflect.Type
		want string
	}{
		{reflect.TypeFor[reviewNumber](), "encoding/json"},
		{reflect.TypeFor[rand.PCG](), "math/rand/v2"},
		{reflect.TypeFor[int](), ""},
		{reflect.TypeFor[*reviewNumber](), ""},
		{unnamedWithMethod, ""},
	} {
		if got := witness.typ.PkgPath(); got != witness.want {
			t.Errorf("PkgPath(%v) = %q, want %q", witness.typ, got, witness.want)
		}
	}
}
