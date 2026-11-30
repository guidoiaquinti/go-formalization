package jsontext

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

type nameFixture struct {
	Operation, Index, EndCapacity, ByteCapacity int
	Offsets                                     []int
	Local, Extra                                []byte
	Want                                        string
}

func commaIntegers[Word ~byte | ~int](items []Word) string {
	words := make([]string, 0, len(items))
	for _, i := range items {
		words = append(words, strconv.Itoa(int(i)))
	}
	return strings.Join(words, ",")
}

func namesView(s objectNameStack) string {
	return commaIntegers(s.offsets) + "/" + commaIntegers(s.unquotedNames)
}

func namesCapacity[T any](view []T) string {
	if view == nil {
		return "nil"
	}
	return strconv.Itoa(cap(view))
}

func nameStep(c nameFixture) (row string) {
	defer func() {
		if recover() != nil {
			row = "panic"
		}
	}()
	var s objectNameStack
	if c.EndCapacity >= 0 {
		s.offsets = append(make([]int, 0, c.EndCapacity), c.Offsets...)
	}
	if c.ByteCapacity >= 0 {
		s.unquotedNames = append(make([]byte, 0, c.ByteCapacity), c.Local...)
	}
	switch c.Operation {
	case 0:
		s.reset()
		return fmt.Sprintf("%s|%s|%s", namesView(s), namesCapacity(s.offsets), namesCapacity(s.unquotedNames))
	case 1:
		return strconv.Itoa(s.length())
	case 2:
		s.ensureCopiedBuffer()
		return "ok"
	case 3:
		return commaIntegers(s.getUnquoted(c.Index))
	case 4:
		s.push()
	case 5:
		s.ReplaceLastQuotedOffset(c.Index)
	case 6:
		s.replaceLastUnquotedName(string(c.Extra))
	case 7:
		s.clearLast()
	case 8:
		s.pop()
	default:
		data := bytes.Clone(c.Extra)
		s.copyQuotedBuffer(data)
		return namesView(s) + "|" + commaIntegers(data)
	}
	return namesView(s)
}

func TestGoLeanObjectNames(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSONTEXT_OBJECT_NAMES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []nameFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := nameStep(c); got != c.Want {
			t.Fatalf("row %d op %d index %d offsets %v local %q extra %q: Go %q, Lean %q", i, c.Operation, c.Index,
				c.Offsets, c.Local, c.Extra, got, c.Want)
		}
	}
	t.Logf("%d object-name stack observations agree", len(cases))
}
