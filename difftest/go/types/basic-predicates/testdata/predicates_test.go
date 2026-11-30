package types

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanBasicPredicates(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_BASIC_PREDICATES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	iface := NewInterfaceType(nil, nil)
	param := NewTypeParam(NewTypeName(1, nil, "P", nil), iface)
	observe := func(predicate func() bool) (out string) {
		defer func() {
			if recover() != nil {
				out = "panic"
			}
		}()
		return strconv.FormatBool(predicate())
	}
	for i := 0; ; i++ {
		var row struct {
			Mode, Flags, Mask int
			Want              string
		}
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no BasicInfo predicate rows")
			}
			t.Logf("pinned type predicates matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		basic := &Basic{kind: Invalid, info: BasicInfo(row.Flags), name: "fixture"}
		var value Type
		switch row.Mode {
		case 0:
			value = basic
		case 1:
			value = NewNamed(NewTypeName(1, nil, "B", nil), basic, nil)
		case 2:
			value = NewAlias(NewTypeName(1, nil, "A", nil), basic)
		case 3:
			value = NewSlice(Typ[Bool])
		case 4:
			value = nil
		case 5:
			value = (*Basic)(nil)
		case 6:
			value = Typ[Invalid]
		case 7:
			value = NewAlias(NewTypeName(1, nil, "A", nil), Typ[Invalid])
		case 8:
			value = param
		case 9:
			value = NewAlias(NewTypeName(1, nil, "A", nil), param)
		case 10:
			value = iface
		case 11:
			value = NewNamed(NewTypeName(1, nil, "I", nil), iface, nil)
		case 12:
			value = (*Interface)(nil)
		case 13:
			value = (*TypeParam)(nil)
		}
		var parts []string
		for _, predicate := range []func(Type) bool{
			isValid, hasName, isTypeLit, isTyped, isUntyped, isUntypedNumeric, isTypeParam,
			IsInterface, isNonTypeParamInterface, func(t Type) bool { return isBasic(t, BasicInfo(row.Mask)) },
			isBoolean, isInteger, isUnsigned, isFloat, isComplex, isNumeric, isString, isIntegerOrFloat, isConstType,
		} {
			parts = append(parts, observe(func() bool { return predicate(value) }))
		}
		if got := strings.Join(parts, "|"); got != row.Want {
			t.Fatalf("row %d (%+v): Go = %q, want %q", i, row, got, row.Want)
		}
	}
}
