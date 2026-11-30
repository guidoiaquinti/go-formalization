package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanReviewFloatUnsigned(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REVIEW_FLOAT_UNSIGNED"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	type operand struct {
		Mantissa string
		Exponent int32
	}
	build := func(o operand, negative bool) *Float {
		n, ok := new(Int).SetString(o.Mantissa, 10)
		if !ok || len(n.abs) != 1 {
			t.Fatalf("invalid fixture operand %+v", o)
		}
		return &Float{form: finite, neg: negative, exp: o.Exponent, prec: _W, mant: n.abs}
	}
	operations := []func(*Float, *Float, *Float){(*Float).uadd, (*Float).usub, (*Float).umul, (*Float).uquo}
	for i := 0; ; i++ {
		var r struct {
			X, Y                                 operand
			Operation, Negative, Precision, Mode int
			Want                                 string
		}
		if err := d.Decode(&r); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d independent unsigned magnitude rows", i)
				return
			}
			t.Fatal(err)
		}
		x, y := build(r.X, false), build(r.Y, true)
		z := &Float{neg: r.Negative != 0, exp: -17, prec: uint32(r.Precision), mode: RoundingMode(r.Mode), acc: Below}
		operations[r.Operation](z, x, y)
		got := fmt.Sprintf("%d:%d:%d:%d", z.form, map[bool]int{true: 1}[z.neg], z.exp, z.acc)
		if z.form == finite {
			got += ":" + (&Int{abs: z.mant}).String()
		}
		if got != r.Want || z.prec != uint32(r.Precision) || z.mode != RoundingMode(r.Mode) {
			t.Fatalf("row %d got %s or changed metadata, want %s", i+1, got, r.Want)
		}
	}
}
