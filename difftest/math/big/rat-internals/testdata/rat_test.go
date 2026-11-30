package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanRatInternals(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RAT_INTERNALS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	stack := getStack()
	defer stack.free()
	parse := func(value string, negative int) *Int {
		n, ok := new(Int).SetString(value, 10)
		if !ok {
			t.Fatal(value)
		}
		n.neg = negative != 0
		return n
	}
	format := func(x *Int) string {
		sign := 0
		if x.neg {
			sign = 1
		}
		return fmt.Sprintf("%s:%d", (&Int{abs: x.abs}).String(), sign)
	}
	for i := 0; ; i++ {
		var c struct {
			A, B       string
			ANeg, BNeg int
			Want       string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rational-internal cases", i)
				return
			}
			t.Fatal(err)
		}
		z := Rat{a: *parse(c.A, c.ANeg), b: *parse(c.B, c.BNeg)}
		if z.norm() != &z {
			t.Fatal("normalization changed receiver identity")
		}
		for alias := range 3 {
			a, b := parse(c.A, c.ANeg), parse(c.B, c.BNeg)
			target := NewInt(11)
			var backing nat
			switch alias {
			case 1:
				backing = a.abs
			case 2:
				backing = b.abs
			}
			product := (&Int{abs: mulDenom(stack, backing, a.abs, b.abs)}).String()
			a, b = parse(c.A, c.ANeg), parse(c.B, c.BNeg)
			if alias == 1 {
				target = a
			} else if alias == 2 {
				target = b
			}
			target.scaleDenom(stack, a, b.abs)
			got := fmt.Sprintf("%s:%s|%s|%s", format(&z.a), format(&z.b), product, format(target))
			if got != c.Want {
				t.Fatalf("row %d alias %d %+v got %q", i, alias, c, got)
			}
		}
	}
}
