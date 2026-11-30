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

func TestGoLeanAllBasic(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ALL_BASIC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	param := func(bound Type) *TypeParam {
		return NewTypeParam(NewTypeName(1, nil, "P", nil), bound)
	}
	alias := func(rhs Type) *Alias {
		return NewAlias(NewTypeName(1, nil, "A", nil), rhs)
	}
	empty := NewInterfaceType(nil, []Type{Typ[Int], Typ[String]})
	unrestricted := NewInterfaceType(nil, nil)
	union := NewUnion([]*Term{NewTerm(true, Typ[Int]), NewTerm(false, Typ[String])})
	realTerms := NewInterfaceType(nil, []Type{union})
	cachedTerms := func(terms ...*term) *TypeParam {
		return param(&Interface{tset: &_TypeSet{terms: termlist(terms)}})
	}
	slice := NewSlice(Typ[Bool])
	observe := func(pred func() bool) (out string) {
		defer func() {
			if recover() != nil {
				out = "panic"
			}
		}()
		return strconv.FormatBool(pred())
	}
	for i := 0; ; i++ {
		var row struct {
			Mode, Left, Right, Mask int
			Want                    string
		}
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no allBasic rows")
			}
			t.Logf("pinned allBasic and seven wrappers matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		left := &Basic{kind: Int, info: BasicInfo(row.Left), name: "first"}
		right := &Basic{kind: Int, info: BasicInfo(row.Right), name: "second"}
		var ty Type
		switch row.Mode {
		case 0:
			ty = left
		case 1:
			ty = NewNamed(NewTypeName(1, nil, "B", nil), left, nil)
		case 2:
			ty = alias(left)
		case 3:
			ty = slice
		case 4:
			ty = param(unrestricted)
		case 5:
			ty = param(empty)
		case 6:
			ty = cachedTerms(&term{tilde: true, typ: left})
		case 7:
			ty = cachedTerms(&term{tilde: true, typ: left}, &term{typ: right})
		case 8:
			ty = alias(cachedTerms(&term{typ: left}, &term{tilde: true, typ: right}))
		case 9:
			ty = cachedTerms(&term{typ: left}, &term{typ: slice})
		case 10:
			ty = (*Basic)(nil)
		case 11:
			ty = nil
		case 12:
			ty = (*TypeParam)(nil)
		case 13:
			ty = param(realTerms)
		}
		parts := make([]string, 0, 8)
		for _, query := range []func(Type) bool{
			func(ty Type) bool { return allBasic(ty, BasicInfo(row.Mask)) },
			allBoolean, allInteger, allUnsigned, allNumeric, allString, allOrdered, allNumericOrString,
		} {
			parts = append(parts, observe(func() bool { return query(ty) }))
		}
		if got := strings.Join(parts, "|"); got != row.Want {
			t.Fatalf("row %d (%+v): Go=%q, want %q", i, row, got, row.Want)
		}
	}
}
