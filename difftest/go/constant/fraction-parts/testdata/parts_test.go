package constant

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"strings"
	"testing"
)

type partsFixture struct {
	Raw                 uint64
	X, D                int64
	Exponent, Tag, Kind int
	Want                string
}

func TestGoLeanFractionParts(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSTANT_FRACTION_PART_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c partsFixture
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row != 0 {
				t.Logf("%d pinned rows per declaration", row)
				return
			}
			t.Fatal(err)
		}
		rat := ratVal{new(big.Rat).SetFrac64(c.X, c.D)}
		scalar := int64Val(c.X)
		integer := intVal{new(big.Int).Lsh(big.NewInt(c.X), 64)}
		f := new(big.Float).SetPrec(79)
		switch c.Kind {
		case 0:
			zero := 0.0
			if c.X&1 != 0 {
				zero = math.Copysign(0, -1)
			}
			f.SetFloat64(zero)
		case 1:
			f.SetInf(c.X&1 != 0)
		case 2:
			f.SetMantExp(f.SetFloat64(0.5), c.Exponent)
		case 3:
			f.SetMantExp(f.SetFloat64(-0.5), c.Exponent)
		}
		fl := floatVal{f}
		input := []Value{scalar, integer, rat, fl, unknownVal{}, boolVal(true), nil}[c.Tag]
		makeResult := "invalid"
		switch x := makeFloat(f).(type) {
		case unknownVal:
			makeResult = "unknown"
		case floatVal:
			switch {
			case x.val == floatVal0.val && !x.val.Signbit() && x.val.Sign() == 0:
				makeResult = "shared"
			case x.val == f:
				makeResult = "preserved"
			}
		}
		nativeNum := partsRead(func() Value {
			out := Num(input)
			if c.Tag == 1 && out != integer {
				t.Fatal("Num lost original integer identity")
			}
			return out
		})
		got := fmt.Sprintf("%t|%t|%s|%s|%s|%s", smallFloat64(math.Float64frombits(c.Raw)),
			smallFloat(f), makeResult, rat.ExactString(), nativeNum, partsRead(func() Value { return Denom(input) }))
		want := partsOracle(c, rat, integer)
		if got != c.Want || got != want {
			t.Fatalf("row %d %+v: native %q Lean %q independent %q", row, c, got, c.Want, want)
		}
	}
}

func partsRead(f func() Value) (out string) {
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	switch x := f().(type) {
	case int64Val:
		return fmt.Sprintf("s:%d", int64(x))
	case intVal:
		return "b:" + x.val.String()
	case unknownVal:
		return "unknown"
	default:
		return "invalid"
	}
}

func partsOracle(c partsFixture, rat ratVal, large intVal) string {
	frac := c.Kind == 0 || c.Kind >= 2 && c.Exponent >= -4095 && c.Exponent <= 4095
	bits := c.Raw & 0x7fffffffffffffff
	binary64 := bits != 0x7ff0000000000000
	form := [4]string{"shared", "unknown", "preserved", "preserved"}[c.Kind]
	dec := rat.val.Num().String()
	if rat.val.Denom().Cmp(big.NewInt(1)) != 0 {
		dec += "/" + rat.val.Denom().String()
	}
	integer := func(n *big.Int) string {
		if n.IsInt64() {
			return "s:" + n.String()
		}
		return "b:" + n.String()
	}
	n, d := "unknown", "unknown"
	switch c.Tag {
	case 0:
		n, d = fmt.Sprintf("s:%d", c.X), "s:1"
	case 1:
		n, d = "b:"+large.val.String(), "s:1"
	case 2:
		n, d = integer(rat.val.Num()), integer(rat.val.Denom())
	case 3:
		if c.Kind == 0 {
			n, d = "s:0", "s:1"
		} else if frac {
			numerator, denominator := big.NewInt(1), big.NewInt(1)
			if c.Kind == 3 {
				numerator.Neg(numerator)
			}
			if c.Exponent >= 1 {
				numerator.Lsh(numerator, uint(c.Exponent-1))
			} else {
				denominator.Lsh(denominator, uint(1-c.Exponent))
			}
			n, d = integer(numerator), integer(denominator)
		}
	case 5, 6:
		n, d = "panic", "panic"
	}
	return strings.Join([]string{fmt.Sprint(binary64), fmt.Sprint(frac), form, dec, n, d}, "|")
}
