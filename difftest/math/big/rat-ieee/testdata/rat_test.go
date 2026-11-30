package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"os"
	"testing"
)

func TestGoLeanRatIEEE(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RAT_IEEE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	numeric := func(text string) *Int {
		i, ok := new(Int).SetString(text, 10)
		if !ok {
			t.Fatal(text)
		}
		return i
	}
	stk := getStack()
	defer stk.free()
	for i := 0; ; i++ {
		var c struct {
			N, D string
			Bits uint64
			Want string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Rat IEEE rows", i)
				return
			}
			t.Fatal(err)
		}
		r := new(Rat).SetFrac(numeric(c.N), numeric(c.D))
		before := r.String()
		f32, e32 := r.Float32()
		f64, e64 := r.Float64()
		den := r.b.abs
		if len(den) == 0 {
			den = natOne
		}
		q32, qe32 := quotToFloat32(stk, r.a.abs, den)
		q64, qe64 := quotToFloat64(stk, r.a.abs, den)
		if r.String() != before {
			t.Fatal("quotient mutated operands")
		}
		result := r.SetFloat64(math.Float64frombits(c.Bits))
		if result != nil && result != r {
			t.Fatal("receiver identity changed")
		}
		if got := fmt.Sprintf("%d:%t|%d:%t|%d:%t|%d:%t|%t:%s",
			math.Float32bits(f32), e32, math.Float64bits(f64), e64, math.Float32bits(q32), qe32,
			math.Float64bits(q64), qe64, result != nil, r); got != c.Want {
			t.Fatalf("row %d %+v gave %s", i, c, got)
		}
	}
}
