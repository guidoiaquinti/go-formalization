package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"os"
	"testing"
)

func TestGoLeanFloatIEEE(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLOAT_IEEE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Kind, Offset, Mode int
			Negative           bool
			Significand, Want  string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned IEEE conversion rows", i)
				return
			}
			t.Fatal(err)
		}
		z := new(Float).SetPrec(192).SetMode(RoundingMode(c.Mode))
		switch c.Kind {
		case 1:
			n, ok := new(Int).SetString(c.Significand, 10)
			if !ok {
				t.Fatal(c.Significand)
			}
			z.SetInt(n).SetMantExp(z, c.Offset)
		case 2:
			z.SetInf(c.Negative)
		}
		z.neg = c.Negative
		before := z.Text('p', 0)
		f32, a32 := z.Float32()
		f64, a64 := z.Float64()
		if z.Text('p', 0) != before {
			t.Fatal("source changed")
		}
		if got := fmt.Sprintf("%d:%d|%d:%d", math.Float32bits(f32), a32, math.Float64bits(f64), a64); got != c.Want {
			t.Fatalf("row %d %+v gave %q", i, c, got)
		}
	}
}
