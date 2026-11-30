package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"os"
	"testing"
)

type sqrtFixture struct {
	Operation, Form, Negative, Exp, XPrec, XMode, ZPrec, ZMode, Alias int
	Significand                                                       string
	Want                                                              string
}

func TestGoLeanFloatSqrt(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_FLOAT_SQRT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	wire := func(z *Float) string {
		magnitude := "0"
		if z.IsInf() {
			magnitude = "inf"
		} else if z.Sign() != 0 {
			rat, _ := z.Rat(nil)
			magnitude = rat.Abs(rat).String()
		}
		return fmt.Sprintf("%s:%t:%d:%d", magnitude, z.Signbit(), z.Prec(), z.Mode())
	}
	decoder := gob.NewDecoder(file)
	rows := 0
	for {
		var c sqrtFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		rows++
		x := new(Float).SetPrec(uint(c.XPrec)).SetMode(RoundingMode(c.XMode))
		switch c.Form {
		case 0:
			if c.Negative != 0 {
				x.SetFloat64(math.Copysign(0, -1)).SetPrec(uint(c.XPrec))
			}
		case 1:
			significand, ok := new(Int).SetString(c.Significand, 10)
			if !ok || significand.Sign() <= 0 {
				t.Fatalf("invalid significand %q", c.Significand)
			}
			x.SetInt(significand)
			x.SetMantExp(x, c.Exp)
			if c.Negative != 0 {
				x.Neg(x)
			}
		case 2:
			x.SetInf(c.Negative != 0).SetPrec(uint(c.XPrec))
		}
		z := new(Float).SetPrec(uint(c.ZPrec)).SetMode(RoundingMode(c.ZMode))
		if c.Alias != 0 {
			z = x
		}
		before := wire(x)
		got := func() (value string) {
			defer func() {
				if failure := recover(); failure != nil {
					if _, ok := failure.(ErrNaN); !ok {
						panic(failure)
					}
					value = fmt.Sprint(failure)
				}
			}()
			if c.Operation == 0 {
				if z.Sqrt(x) != z {
					t.Fatal("Sqrt returned a different receiver")
				}
			} else {
				z.sqrtInverse(x)
			}
			return wire(z)
		}()
		if z != x && wire(x) != before {
			t.Fatalf("row %+v modified disjoint operand", c)
		}
		if got != c.Want {
			t.Fatalf("row %+v: Go %q", c, got)
		}
	}
	if rows == 0 {
		t.Fatal("no float square root rows")
	}
	t.Logf("compared %d Float square root rows", rows)
}
