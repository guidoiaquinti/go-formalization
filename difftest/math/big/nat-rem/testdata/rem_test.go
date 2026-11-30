package big

import (
	"bufio"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanNatRem(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_NAT_REM"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	parse := func(s string) nat {
		x, ok := new(Int).SetString(s, 10)
		if !ok || x.neg {
			t.Fatalf("invalid operand %q", s)
		}
		return x.abs
	}
	stk := getStack()
	defer stk.free()
	for row := 0; ; row++ {
		var c struct {
			U, V, Want string
			Pending    int
		}
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) && row > 0 {
			t.Logf("%d pinned natural remainder rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		stk.restore(0)
		var live nat
		if c.Pending != 0 {
			live = stk.nat(c.Pending)
			for i := range live {
				live[i] = Word(i + 41)
			}
		}
		u, v := parse(c.U), parse(c.V)
		origU, origV := slices.Clone(u), slices.Clone(v)
		for tag, z := range []nat{nil, u, make(nat, len(u)+1)} {
			text := func() (receipt string) {
				defer func() {
					if panicValue := recover(); panicValue != nil {
						if panicValue != "division by zero" || len(v) != 0 {
							t.Fatalf("row %d destination %d: unexpected panic %v", row, tag, panicValue)
						}
						receipt = "division by zero"
					}
				}()
				out := z.rem(stk, u, v)
				if len(out) > 0 && out[len(out)-1] == 0 {
					t.Fatalf("row %d destination %d: noncanonical remainder", row, tag)
				}
				if tag == 1 && alias(out, u) {
					t.Fatalf("row %d: destination still aliases dividend", row)
				}
				return (&Int{abs: out}).String()
			}()
			if got := fmt.Sprintf("%s|%d", text, stk.save()); got != c.Want {
				t.Fatalf("row %d destination %d: got %s want %s", row, tag, got, c.Want)
			}
			if !slices.Equal(u, origU) || !slices.Equal(v, origV) {
				t.Fatalf("row %d destination %d: changed an operand", row, tag)
			}
			for i, word := range live {
				if word != Word(i+41) {
					t.Fatalf("row %d destination %d: changed live stack word %d", row, tag, i)
				}
			}
		}
	}
}
