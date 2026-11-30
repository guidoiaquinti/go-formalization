package big

import (
	"bufio"
	"encoding/gob"
	"errors"
	"io"
	"os"
	"runtime"
	"slices"
	"testing"
)

func TestGoLeanWordExponent(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_WORD_EXPONENT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	stk := getStack()
	defer stk.free()
	live := stk.nat(9)
	for i := range live {
		live[i] = Word(i + 111)
	}
	saved := stk.save()
	words := func(s string) nat {
		x, ok := new(Int).SetString(s, 10)
		if !ok || x.neg {
			t.Fatalf("invalid nonnegative operand %q", s)
		}
		return x.abs
	}
	describe := func(out nat) string {
		if len(out) > 0 && out[len(out)-1] == 0 {
			t.Fatal("noncanonical exponent result")
		}
		return (&Int{abs: out}).String()
	}
	for row := 0; ; row++ {
		var c struct {
			X, Y           uint64
			Base, Exponent string
			LogModulus     uint
			Want           string
		}
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) && row > 0 {
			t.Logf("%d pinned exponent rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		ordinary := describe(nat{83}.expWW(stk, Word(c.X), Word(c.Y)))
		x, y := words(c.Base), words(c.Exponent)
		oldX, oldY := slices.Clone(x), slices.Clone(y)
		window := func() (value string) {
			defer func() {
				if failure := recover(); failure != nil {
					switch {
					case failure == "big: misuse of expNNWindowed" && len(y) <= 1:
						value = "misuse"
					case len(x) == 0 && len(y) > 1:
						if _, ok := failure.(runtime.Error); !ok {
							panic(failure)
						}
						value = "empty base"
					default:
						panic(failure)
					}
				}
			}()
			return describe(nat{81, 82, 83}.expNNWindowed(stk, x, y, c.LogModulus))
		}()
		if got := ordinary + "|" + window; got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", row, c, got, c.Want)
		}
		if stk.save() != saved || !slices.Equal(x, oldX) || !slices.Equal(y, oldY) {
			t.Fatalf("row %d: saved stack mark or input changed", row)
		}
		for i, x := range live {
			if x != Word(i+111) {
				t.Fatalf("row %d: live stack word %d changed", row, i)
			}
		}
	}
}
