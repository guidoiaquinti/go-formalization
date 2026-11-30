package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanRoundShortest(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ROUND_SHORTEST"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Significand string
			Precision   uint
			Exponent    int
			Want        string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned shortest-decimal rows", i)
				return
			}
			t.Fatal(err)
		}
		m, ok := new(Int).SetString(c.Significand, 10)
		if !ok {
			t.Fatal(c.Significand)
		}
		var decimalValue decimal
		decimalValue.init(m.abs, c.Exponent-int(c.Precision))
		x := new(Float).SetPrec(c.Precision).SetInt(m)
		x.SetMantExp(x, c.Exponent-int(c.Precision))
		roundShortest(&decimalValue, x)
		got := fmt.Sprintf("%s:%d", decimalValue.mant, decimalValue.exp)
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q", i, c, got)
		}
	}
}
