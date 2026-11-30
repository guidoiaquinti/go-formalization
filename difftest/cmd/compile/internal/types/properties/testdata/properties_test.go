package types

import (
	"bufio"
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanCompilerTypeProperties(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_TYPE_PROPERTIES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	lookMem, lookFlags, lookVoid := newSSA("mem"), newSSA("flags"), newSSA("void")
	plain := newSSA("vec128")
	elements := []*Type{TypeMem, lookMem, plain, TypeFlags}
	resultLists := [][]*Type{nil, {TypeMem}, {lookMem}, {TypeMem, plain}, {plain, TypeMem},
		{plain, lookMem}, {TypeMem, TypeMem, plain}, {TypeFlags, plain, TypeMem}}
	for row := 0; ; row++ {
		var c struct {
			Tag, Kind, Second, Results int
			Want                       string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row != 0 {
				t.Logf("%d pinned type-property rows", row)
				return
			}
			t.Fatal(err)
		}
		var ty *Type
		switch c.Tag {
		case 1:
			ty = TypeMem
		case 2:
			ty = TypeFlags
		case 3:
			ty = TypeVoid
		case 4:
			ty = lookMem
		case 5:
			ty = lookFlags
		case 6:
			ty = lookVoid
		case 7:
			ty = plain
		case 8:
			ty = TypeVec128
		case 9:
			ty = NewTuple(TypeMem, elements[c.Second])
		case 10:
			ty = NewResults(resultLists[c.Results])
		case 11:
			ty = UntypedString
		case 12:
			ty = UntypedBool
		case 13:
			switch Kind(c.Kind) {
			case TTUPLE:
				ty = NewTuple(plain, elements[c.Second])
			case TRESULTS:
				ty = NewResults(resultLists[c.Results])
			default:
				ty = &Type{kind: Kind(c.Kind)}
			}
		}
		actual := make([]string, 0, 8)
		if ty == nil {
			for range 7 {
				actual = append(actual, "-")
			}
		} else {
			for _, yes := range []bool{ty.IsMemory(), ty.IsFlags(), ty.IsVoid(), ty.IsTuple(), ty.IsResults(), ty.IsSIMD(), ty.IsPtrShaped()} {
				actual = append(actual, strconv.FormatBool(yes))
			}
		}
		actual = append(actual, strconv.FormatBool(ty.IsUntyped()))
		if got := strings.Join(actual, "|"); got != c.Want {
			t.Fatalf("row %d %+v: native %q expected %q", row, c, got, c.Want)
		}
	}
}
