package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanNatScalar(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_SCALAR"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	parse := func(text string) nat {
		n, ok := new(Int).SetString(text, 10)
		if !ok {
			t.Fatal(text)
		}
		return n.abs
	}
	code := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	text := func(x nat) string { return (&Int{abs: x.norm()}).String() }
	for row := 0; ; row++ {
		var c struct {
			X, Z, Want                                                  string
			N, Cap, Len, Nil, Negative, FactorNegative, Alias, Exponent int
			Factor, Base, PowBase                                       uint64
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned natural scalar rows", row)
				return
			}
			t.Fatal(err)
		}
		var old nat
		if c.Nil == 0 {
			old = make(nat, c.Cap)
			copy(old, parse(c.Z))
		}
		x := &Int{abs: parse(c.X), neg: c.Negative != 0}
		z := &Int{abs: old[:c.Len]}
		if c.Alias != 0 {
			x.abs = old[:c.N]
		}
		before := slices.Clone(x.abs)
		rendered := x.abs.String()
		m, n := maxPow(Word(c.Base))
		p := pow(Word(c.PowBase), c.Exponent)
		mulW(z, x, c.FactorNegative != 0, Word(c.Factor))
		q := z.abs
		reused := cap(q) == 0 && cap(old) == 0 || alias(q, old)
		got := fmt.Sprintf("%d:%d|%d|%d:%d:%d:%d:%s:%s:%d|%s", m, n, p, len(q), cap(q), code(q == nil),
			code(reused), text(q[:cap(q)]), text(old), code(z.neg), rendered)
		if got != c.Want || c.Alias == 0 && !slices.Equal(x.abs, before) || x.neg != (c.Negative != 0) {
			t.Fatalf("row %d %+v Go %q", row, c, got)
		}
	}
}
