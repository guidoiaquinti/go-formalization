package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"os"
	"testing"
)

func TestGoLeanFloatMantExp(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLOAT_MANT_EXP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	wire := func(x *Float) string {
		value := "zero"
		switch x.form {
		case inf:
			value = "infinity"
		case finite:
			m := new(Int).SetBits(append([]Word(nil), x.mant...))
			z := m.TrailingZeroBits()
			m.Rsh(m, z)
			exp := int64(x.exp) - int64(len(x.mant))*_W + int64(z)
			value = fmt.Sprintf("finite:%s:%d", m, exp)
		}
		return fmt.Sprintf("%s:%t:%d:%d:%d", value, x.neg, x.prec, x.mode, x.acc)
	}
	for i := 0; ; i++ {
		var c struct {
			Kind, Precision, Mode, Accuracy int
			Sig                             uint64
			Negative                        bool
			Exp, Delta                      int64
			Want                            string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Float exponent rows", i)
				return
			}
			t.Fatal(err)
		}
		x := new(Float).SetPrec(uint(c.Precision)).SetMode(RoundingMode(c.Mode))
		switch c.Kind {
		case 0:
			if c.Negative {
				x.SetFloat64(math.Copysign(0, -1)).SetPrec(uint(c.Precision))
			}
		case 1:
			x.SetUint64(c.Sig)
			x.neg = c.Negative
			x.exp = int32(c.Exp)
		case 2:
			x.SetInf(c.Negative)
		}
		x.acc = Accuracy(c.Accuracy)
		original := wire(x)
		query := x.MantExp(nil)
		m := new(Float).SetInf(!c.Negative)
		exp := x.MantExp(m)
		self := new(Float).Copy(x)
		if sameExp := self.MantExp(self); sameExp != exp || wire(self) != wire(m) {
			t.Fatal("aliased MantExp changed the result")
		}
		out := new(Float).SetPrec(29)
		if out.SetMantExp(x, int(c.Delta)) != out {
			t.Fatal("receiver identity changed")
		}
		self.Copy(x)
		if self.SetMantExp(self, int(c.Delta)) != self || wire(self) != wire(out) {
			t.Fatal("aliased SetMantExp changed the result")
		}
		if wire(x) != original {
			t.Fatal("distinct source changed")
		}
		got := fmt.Sprintf("%d/%d/%s|%s", query, exp, wire(m), wire(out))
		if got != c.Want {
			t.Fatalf("row %d %+v gave %q", i, c, got)
		}
	}
}
