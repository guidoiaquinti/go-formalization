package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanFloatRound(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLOAT_ROUND"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c struct {
			Form, Negative, Precision, Mode, Accuracy, Words, Sticky int
			Exponent, NewExponent                                    int64
			Mantissa, Want                                           string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned Float rounding rows", row)
				return
			}
			t.Fatal(err)
		}
		build := func() *Float {
			m, ok := new(Int).SetString(c.Mantissa, 10)
			if !ok || len(m.abs) != c.Words {
				t.Fatalf("invalid fixture mantissa %q", c.Mantissa)
			}
			return &Float{form: form(c.Form), neg: c.Negative == 1, prec: uint32(c.Precision),
				mode: RoundingMode(c.Mode), exp: int32(c.Exponent), acc: Accuracy(c.Accuracy), mant: m.abs}
		}
		wire := func(v *Float) string {
			return fmt.Sprintf("%d:%d:%d:%d:%s", v.form, v.exp, v.acc, len(v.mant), (&Int{abs: v.mant.norm()}).String())
		}
		z, w := build(), build()
		z.round(uint(c.Sticky))
		w.setExpAndRound(c.NewExponent, uint(c.Sticky))
		if z.neg != (c.Negative == 1) || z.prec != uint32(c.Precision) || z.mode != RoundingMode(c.Mode) ||
			w.neg != z.neg || w.prec != z.prec || w.mode != z.mode {
			t.Fatal("rounding changed sign, precision or mode")
		}
		if got := wire(z) + "|" + wire(w); got != c.Want {
			t.Fatalf("row %d %+v: Go %s", row, c, got)
		}
	}
}
