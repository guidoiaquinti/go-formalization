package big

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanIntMulLow(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INT_MUL_LOW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(bufio.NewReader(f))
	stk := getStack()
	defer stk.free()
	parse := func(text string) *Int {
		v, ok := new(Int).SetString(text, 10)
		if !ok {
			t.Fatal(text)
		}
		return v
	}
	magnitude := func(words nat) string { return (&Int{abs: words.norm()}).String() }
	for row := 0; ; row++ {
		var c struct {
			Z, X, Y, Want       string
			M, N, Cap, Nil, Tag int
			Stack               bool
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned signed product and low-word rows", row)
				return
			}
			t.Fatal(err)
		}
		x, y := parse(c.X), parse(c.Y)
		if len(x.abs) != c.M || len(y.abs) != c.N {
			t.Fatal("invalid normalized fixture")
		}
		var old nat
		if c.Nil == 0 {
			old = make(nat, c.Cap)
			copy(old, parse(c.Z).abs)
		}
		z := &Int{abs: old[:len(old)/2]}
		switch c.Tag {
		case 1:
			x.abs = old[:c.M]
			z = x
		case 2:
			y.abs = old[:c.N]
			z = y
		case 3:
			y = x
		case 4:
			x.abs = old[:c.M]
			y = x
			z = x
		}
		xSign, ySign := x.neg, y.neg
		beforeX, beforeY := slices.Clone(x.abs), slices.Clone(y.abs)
		low := fmt.Sprintf("%d:%d", low32(x.abs), low64(x.abs))
		if !slices.Equal(beforeX, x.abs) {
			t.Fatal("projection changed source")
		}
		var supplied *stack
		if c.Stack {
			supplied = stk
		}
		z.mul(supplied, x, y)
		if z != x && (!slices.Equal(beforeX, x.abs) || x.neg != xSign) ||
			z != y && (!slices.Equal(beforeY, y.abs) || y.neg != ySign) {
			t.Fatal("changed separate operand")
		}
		reuse := cap(z.abs) == 0 && cap(old) == 0 || alias(z.abs, old)
		got := fmt.Sprintf("%t:%d:%d:%t:%t:%s:%s|%s", z.neg, len(z.abs), cap(z.abs), z.abs == nil, reuse,
			magnitude(z.abs[:cap(z.abs)]), magnitude(old), low)
		if got != c.Want {
			t.Fatalf("row %d %+v: pinned Go gave %q", row, c, got)
		}
	}
}
