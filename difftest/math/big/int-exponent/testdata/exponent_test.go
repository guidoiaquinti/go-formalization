package big

import (
	"bufio"
	"encoding/gob"
	"errors"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanIntExponent(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_INT_EXPONENT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	parse := func(s string) *Int {
		if s == "nil" {
			return nil
		}
		n, ok := new(Int).SetString(s, 10)
		if !ok {
			t.Fatalf("invalid fixture integer %q", s)
		}
		return n
	}
	text := func(i *Int) string {
		if i == nil {
			return "nil"
		}
		return i.String()
	}
	methods := []func(*Int, *Int, *Int, *Int) *Int{
		(*Int).Exp, (*Int).expSlow,
		func(z, x, y, m *Int) *Int { return z.exp(x, y, m, false) },
		func(z, x, y, m *Int) *Int { return z.exp(x, y, m, true) },
	}
	for row := 0; ; row++ {
		var c struct {
			X, Y, M  string
			Receiver int
			Want     string
		}
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) && row > 0 {
			t.Logf("%d pinned Int exponent cases", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		for i, call := range methods {
			x, y, m := parse(c.X), parse(c.Y), parse(c.M)
			z := []*Int{nil, NewInt(-83), x, y, m}[c.Receiver]
			before := text(z)
			result := func() (receipt string) {
				defer func() {
					if r := recover(); r != nil {
						if _, ok := r.(runtime.Error); !ok || (x != nil && y != nil && z != nil) {
							panic(r)
						}
						receipt = "nil pointer"
					}
				}()
				got := call(z, x, y, m)
				if got == nil {
					if text(z) != before {
						t.Fatalf("row %d method %d: failed inverse changed receiver", row, i)
					}
					return "no inverse"
				}
				if got != z {
					t.Fatalf("row %d method %d: returned different receiver", row, i)
				}
				return got.String()
			}()
			if result != c.Want {
				t.Fatalf("row %d method %d %+v: Go %q, Lean %q", row, i, c, result, c.Want)
			}
			for j, op := range []*Int{x, y, m} {
				if op != z && text(op) != []string{c.X, c.Y, c.M}[j] {
					t.Fatalf("row %d method %d: changed separate operand %d", row, i, j)
				}
			}
		}
	}
}
