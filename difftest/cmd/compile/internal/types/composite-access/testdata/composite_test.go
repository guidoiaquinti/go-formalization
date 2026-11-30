package types

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanCompilerTypeComposites(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_TYPE_COMPOSITES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	elements := []*Type{newType(TINT), newType(TINT), newType(TBOOL), newType(TSTRING)}
	build := func(tag int, elem, key *Type, bound int64, dir ChanDir) *Type {
		switch tag {
		case 1:
			return NewPtr(elem)
		case 2:
			return newType(TUNSAFEPTR)
		case 3:
			return NewArray(elem, bound)
		case 4:
			return NewChan(elem, dir)
		case 5:
			return NewInterface(nil)
		case 6:
			return NewMap(key, elem)
		case 7:
			return NewSlice(elem)
		case 8:
			return newType(TSTRING)
		case 9:
			return NewStruct(nil)
		default:
			return newType(TBOOL)
		}
	}
	for row := 0; ; row++ {
		var c struct {
			Tag, Element, Direction int
			Bound                   int64
			Want                    string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned composite type rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		ty := build(c.Tag, elements[c.Element], elements[(c.Element+1)%len(elements)], c.Bound, ChanDir(c.Direction))
		flags := []bool{ty.IsPtr(), ty.IsUnsafePtr(), ty.IsArray(), ty.IsChan(), ty.IsInterface(), ty.IsMap(), ty.IsSlice(), ty.IsString(), ty.IsStruct()}
		observations := make([]string, 0, 12)
		for _, b := range flags {
			observations = append(observations, strconv.FormatBool(b))
		}
		elem, bound, dir := "-", "-", "-"
		switch c.Tag {
		case 1, 3, 4, 6, 7:
			got := ty.Elem()
			if got != elements[c.Element] {
				t.Fatalf("row %d: Elem did not preserve exact type pointer", row)
			}
			elem = strconv.Itoa(c.Element)
		}
		if c.Tag == 3 {
			bound = strconv.FormatInt(ty.NumElem(), 10)
		}
		if c.Tag == 4 {
			dir = fmt.Sprint(int(ty.ChanDir()))
		}
		observations = append(observations, elem, bound, dir)
		if got := strings.Join(observations, "|"); got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
