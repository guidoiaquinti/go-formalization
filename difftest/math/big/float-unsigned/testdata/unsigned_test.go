package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanFloatUnsigned(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLOAT_UNSIGNED"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	type operand struct {
		Mantissa string
		Words    int
		Exponent int32
	}
	for i := 0; ; i++ {
		var c struct {
			X, Y                             operand
			Negative, Precision, Mode, Alias int
			OldExponent                      int32
			Want                             string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned unsigned magnitude rows", i)
				return
			}
			t.Fatal(err)
		}
		build := func(o operand, negative bool) *Float {
			m, ok := new(Int).SetString(o.Mantissa, 10)
			if !ok || len(m.abs) != o.Words {
				t.Fatalf("invalid fixture operand %+v", o)
			}
			return &Float{form: finite, neg: negative, exp: o.Exponent, prec: uint32(o.Words * _W), mant: m.abs}
		}
		wire := func(v *Float) string {
			return fmt.Sprintf("%d:%d:%d:%d:%d:%s", v.form, map[bool]int{true: 1}[v.neg], v.exp, v.acc,
				len(v.mant), (&Int{abs: v.mant.norm()}).String())
		}
		var states []string
		for _, operation := range []func(*Float, *Float, *Float){(*Float).uadd, (*Float).usub, (*Float).umul, (*Float).uquo} {
			x, y := build(c.X, false), build(c.Y, true)
			z := &Float{exp: c.OldExponent}
			switch c.Alias {
			case 1:
				z = x
			case 2:
				z = y
			case 3:
				y = x
			}
			z.neg, z.prec, z.mode, z.acc = c.Negative != 0, uint32(c.Precision), RoundingMode(c.Mode), Below
			if z.prec == 0 || z.exp != c.OldExponent {
				t.Fatal("invalid destination fixture")
			}
			beforeX, beforeY := wire(x), wire(y)
			operation(z, x, y)
			if (z != x && wire(x) != beforeX) || (z != y && wire(y) != beforeY) ||
				z.prec != uint32(c.Precision) || z.mode != RoundingMode(c.Mode) {
				t.Fatal("operation changed an input or receiver precision/mode")
			}
			states = append(states, wire(z))
		}
		if got := strings.Join(states, "|"); got != c.Want {
			t.Fatalf("row %d %+v: Go %s", i, c, got)
		}
	}
}
