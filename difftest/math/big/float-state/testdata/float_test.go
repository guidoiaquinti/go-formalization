package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"testing"
)

type fixtureFloatState struct {
	Kind, Exp, Precision, Mode, Accuracy int
	Sig                                  uint64
	Negative                             bool
}

func TestGoLeanFloatState(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_BIG_FLOAT_STATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	build := func(s fixtureFloatState) *Float {
		x := new(Float)
		x.SetPrec(uint(s.Precision))
		x.SetMode(RoundingMode(s.Mode))
		switch s.Kind {
		case 0:
			if s.Negative {
				x.SetFloat64(math.Copysign(0, -1))
			}
		case 1:
			x.SetUint64(s.Sig)
			x.SetMantExp(x, s.Exp)
			if s.Negative {
				x.Neg(x)
			}
		case 2:
			x.SetInf(s.Negative)
		}
		// SetFloat64 may initialize precision when producing a signed zero.
		if s.Kind != 1 {
			x.SetPrec(uint(s.Precision))
		}
		x.acc = Accuracy(s.Accuracy)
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
		return fmt.Sprintf("%s:%t:%d:%d:%d", magnitude, x.Signbit(), x.Prec(), x.Mode(), x.Acc())
	}
	for row := 0; ; row++ {
		var c struct {
			X, Z        fixtureFloatState
			Alias, Sign bool
			Mode        int
			Want        string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned float state rows", row)
				return
			}
			t.Fatal(err)
		}
		ops := []func(z, x *Float) *Float{
			(*Float).Set, (*Float).Copy, (*Float).Abs, (*Float).Neg,
			func(z, x *Float) *Float { return z.SetInf(c.Sign) },
			func(z, x *Float) *Float { return z.SetMode(RoundingMode(c.Mode)) },
		}
		var fields []string
		for _, op := range ops {
			x, z := build(c.X), build(c.Z)
			if c.Alias {
				z = x
			}
			before := wire(x)
			if op(z, x) != z {
				t.Fatal("receiver identity changed")
			}
			if !c.Alias && wire(x) != before {
				t.Fatal("source mutated")
			}
			fields = append(fields, wire(z))
		}
		if got := strings.Join(fields, "|"); got != c.Want {
			t.Fatalf("row %d %+v gave %s", row, c, got)
		}
	}
}
