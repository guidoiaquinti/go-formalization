package big

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"testing"
)

type arithmeticOperand struct {
	Kind, Sign, Exp, Prec, Mode int
	Sig                         uint64
}

func TestGoLeanFloatArith(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLOAT_ARITH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	build := func(o arithmeticOperand) *Float {
		x := new(Float).SetPrec(uint(o.Prec)).SetMode(RoundingMode(o.Mode))
		switch o.Kind {
		case 0:
			if o.Sign != 0 {
				x.SetFloat64(math.Copysign(0, -1))
			}
		case 1:
			x.SetUint64(o.Sig)
			x.SetMantExp(x, o.Exp)
			if o.Sign != 0 {
				x.Neg(x)
			}
		case 2:
			x.SetInf(o.Sign != 0)
		}
		if o.Kind != 1 {
			x.SetPrec(uint(o.Prec))
		}
		return x
	}
	wire := func(x *Float) string {
		magnitude := "0"
		if x.IsInf() {
			magnitude = "inf"
		} else if x.Sign() != 0 {
			r, _ := x.Rat(nil)
			magnitude = r.Abs(r).String()
		}
		return fmt.Sprintf(":%s:%t:%d:%d:%d", magnitude, x.Signbit(), x.Prec(), x.Mode(), x.Acc())
	}
	for i := 0; ; i++ {
		var c struct {
			X, Y                          arithmeticOperand
			Prec, Mode, Destination, Same int
			Want                          string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Float arithmetic rows", i)
				return
			}
			t.Fatal(err)
		}
		var fields []string
		for _, op := range []func(*Float, *Float, *Float) *Float{(*Float).Add, (*Float).Sub, (*Float).Mul} {
			x, y := build(c.X), build(c.Y)
			if c.Same != 0 {
				y = x
			}
			z := new(Float).SetPrec(uint(c.Prec)).SetMode(RoundingMode(c.Mode))
			switch c.Destination {
			case 1:
				z = x
			case 2:
				z = y
			}
			xb, yb := wire(x), wire(y)
			var failure string
			func() {
				defer func() {
					if v := recover(); v != nil {
						e, ok := v.(ErrNaN)
						if !ok {
							panic(v)
						}
						failure = e.Error()
					}
				}()
				if op(z, x, y) != z {
					t.Fatal("operation returned a different receiver")
				}
			}()
			if x != z && xb != wire(x) || y != z && yb != wire(y) {
				t.Fatalf("row %d changed distinct input", i)
			}
			fields = append(fields, failure+wire(z))
		}
		if got := strings.Join(fields, "|"); got != c.Want {
			t.Fatalf("row %d %+v got %q", i, c, got)
		}
	}
}
