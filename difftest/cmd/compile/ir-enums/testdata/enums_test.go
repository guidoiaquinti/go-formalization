package ir

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type formattingState struct {
	bytes.Buffer
	plus bool
}

func (s *formattingState) Flag(c int) bool        { return c == '+' && s.plus }
func (s *formattingState) Width() (int, bool)     { return 10, true }
func (s *formattingState) Precision() (int, bool) { return 2, true }

func TestGoLeanIREnums(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_IR_ENUMS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Op, Class, Verb, Plus int
			Want                  string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		op := Op(row.Op)
		s := formattingState{plus: row.Plus != 0}
		op.Format(&s, rune(row.Verb))
		slice := "-"
		switch op {
		case OSLICE, OSLICEARR, OSLICESTR, OSLICE3, OSLICE3ARR:
			slice = strconv.FormatBool(op.IsSlice3())
		}
		formatted := s.Bytes()
		octets := make([]string, len(formatted))
		for i, b := range formatted {
			octets[i] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%s:%s:%s:%t:%s:%s", op.String(), op.GoString(), strings.Join(octets, ","), op.IsCmp(), slice, Class(row.Class).String())
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}
