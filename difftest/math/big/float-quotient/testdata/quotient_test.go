package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type floatQuotientState struct {
	Kind, Offset, Precision, Mode int
	Significand                   uint64
	Negative                      bool
}

func TestGoLeanFloatQuotient(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLOAT_QUOTIENT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	build := func(s floatQuotientState) *Float {
		v := new(Float).SetPrec(uint(s.Precision)).SetMode(RoundingMode(s.Mode))
		if s.Kind == 1 {
			v.SetUint64(s.Significand).SetMantExp(v, s.Offset)
		}
		if s.Kind == 2 {
			v.SetInf(s.Negative)
		}
		v.neg = s.Negative
		return v
	}
	wire := func(v *Float) string {
		m := "0"
		if v.IsInf() {
			m = "inf"
		} else if v.Sign() != 0 {
			r, _ := v.Rat(nil)
			m = r.Abs(r).String()
		}
		return fmt.Sprintf("%s:%t:%d:%d:%d", m, v.neg, v.prec, v.mode, v.acc)
	}
	call := func(z *Float, fn func() *Float) (observed string) {
		defer func() {
			if p := recover(); p != nil {
				if err, ok := p.(ErrNaN); ok {
					observed = "panic:" + err.Error() + ":" + wire(z)
				} else {
					panic(p)
				}
			}
		}()
		if fn() != z {
			t.Fatal("receiver identity changed")
		}
		return wire(z)
	}
	for i := 0; ; i++ {
		var c struct {
			X, Y                   floatQuotientState
			Precision, Mode, Alias int
			N, D, Want             string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned float quotient rows", i)
				return
			}
			t.Fatal(err)
		}
		x, y := build(c.X), build(c.Y)
		originalX, originalY := wire(x), wire(y)
		target := func() *Float { return new(Float).SetPrec(uint(c.Precision)).SetMode(RoundingMode(c.Mode)) }
		z := target()
		if c.Alias == 1 {
			z = x
		}
		if c.Alias == 2 {
			z = y
		}
		q := call(z, func() *Float { return z.Quo(x, y) })
		if c.Alias != 1 && wire(x) != originalX || c.Alias != 2 && wire(y) != originalY {
			t.Fatal("nonaliased operand changed")
		}
		n, ok := new(Int).SetString(c.N, 10)
		if !ok {
			t.Fatal(c.N)
		}
		den, ok := new(Int).SetString(c.D, 10)
		if !ok {
			t.Fatal(c.D)
		}
		r := new(Rat).SetFrac(n, den)
		before := r.String()
		dst := target()
		converted := call(dst, func() *Float { return dst.SetRat(r) })
		if r.String() != before {
			t.Fatal("rational operand changed")
		}
		if q+"|"+converted != c.Want {
			t.Fatalf("row %d %+v gave %s|%s", i, c, q, converted)
		}
	}
}
