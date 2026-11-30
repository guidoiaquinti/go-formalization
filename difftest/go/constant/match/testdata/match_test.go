package constant

import (
	"encoding/gob"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanConstantMatch(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSTANT_MATCH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	input := func(tag int, value int64) Value {
		switch tag {
		case 0:
			return nil
		case 1:
			return MakeUnknown()
		case 2:
			return MakeBool(value&1 != 0)
		case 3:
			return MakeString(strconv.FormatInt(value, 10))
		case 4:
			return MakeInt64(value)
		case 5:
			return intVal{big.NewInt(value)}
		case 6:
			return ratVal{big.NewRat(value, 4)}
		case 7:
			return floatVal{newFloat().SetRat(big.NewRat(value, 8))}
		default:
			return complexVal{MakeInt64(value), MakeInt64(1)}
		}
	}
	tagOf := func(v Value) int {
		switch v.(type) {
		case nil:
			return 0
		case unknownVal:
			return 1
		case boolVal:
			return 2
		case *stringVal:
			return 3
		case int64Val:
			return 4
		case intVal:
			return 5
		case ratVal:
			return 6
		case floatVal:
			return 7
		case complexVal:
			return 8
		default:
			t.Fatalf("unexpected value representation %T", v)
			return -1
		}
	}
	exactReal := func(v Value) *big.Rat {
		switch v := v.(type) {
		case int64Val:
			return big.NewRat(int64(v), 1)
		case intVal:
			return new(big.Rat).SetInt(v.val)
		case ratVal:
			return v.val
		case floatVal:
			r, _ := v.val.Rat(nil)
			return r
		default:
			t.Fatalf("expected real value, got %T", v)
			return nil
		}
	}
	for row := 0; ; row++ {
		var c struct {
			A, B  int
			X, Y  int64
			Lower bool
			Want  string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned constant matching rows", row)
				return
			}
			t.Fatal(err)
		}
		a, b := input(c.A, c.X), input(c.B, c.Y)
		original := [2]Value{a, b}
		verify := func(v Value, want string) {
			var tag, from, promoted int
			if n, err := fmt.Sscanf(want, "%d:%d:%d", &tag, &from, &promoted); n != 3 || err != nil {
				t.Fatal(want, err)
			}
			if got := tagOf(v); got != tag {
				t.Fatalf("row %d: carrier %d want %d", row, got, tag)
			}
			o := original[from]
			if promoted == 0 {
				if v != o {
					t.Fatalf("row %d: original operand %d not preserved", row, from)
				}
				return
			}
			if z, ok := v.(complexVal); ok {
				if z.re != o || exactReal(z.im).Sign() != 0 {
					t.Fatalf("row %d: bad complex lift", row)
				}
			} else if exactReal(v).Cmp(exactReal(o)) != 0 {
				t.Fatalf("row %d: promotion changed exact value", row)
			}
		}
		pairs := strings.Split(c.Want, "|")
		checkPair := func(x, y Value, want string) {
			pair := strings.Split(want, "/")
			verify(x, pair[0])
			verify(y, pair[1])
		}
		x, y := match(a, b)
		checkPair(x, y, pairs[0])
		if c.Lower {
			x, y = match0(a, b)
			checkPair(x, y, pairs[1])
		}
	}
}
