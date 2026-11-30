package constant

import (
	"encoding/gob"
	"io"
	"math"
	"math/big"
	"os"
	"testing"
)

func TestGoLeanFloatString(t *testing.T) {
	type row struct {
		Tag, Exp, Precision int
		N, D, Want          string
	}
	file, err := os.Open(os.Getenv("GOLEAN_CONSTANT_FLOAT_STRING"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	parse := func(raw string) *big.Int {
		n, ok := new(big.Int).SetString(raw, 10)
		if !ok {
			t.Fatalf("invalid integer %q", raw)
		}
		return n
	}
	counts := [2]int{}
	for i := 0; ; i++ {
		var c row
		if err := decoder.Decode(&c); err == io.EOF {
			t.Logf("pinned ratVal.String matched %d rows and floatVal.String matched %d rows", counts[0], counts[1])
			return
		} else if err != nil {
			t.Fatal(err)
		}
		n := parse(c.N)
		var got string
		if c.Tag == 0 {
			r := new(big.Rat).SetFrac(n, parse(c.D))
			got = (ratVal{r}).String()
			counts[0]++
		} else {
			f := new(big.Float).SetPrec(uint(c.Precision))
			switch c.Tag {
			case 1:
				f.SetInt(n)
				f.SetMantExp(f, c.Exp)
			case 2:
				f.SetFloat64(math.Copysign(0, float64(n.Sign())))
			case 3:
				f.SetInf(n.Sign() < 0)
			}
			got = (floatVal{f}).String()
			counts[1]++
		}
		if got != c.Want {
			t.Fatalf("row %d tag %d %s/%s scale %d: Go got %q, Lean got %q", i, c.Tag, c.N, c.D, c.Exp, got, c.Want)
		}
	}
}
