package constant

import (
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"testing"
)

func TestGoLeanFloatObservers(t *testing.T) {
	type row struct {
		Tag, Exp, Precision int
		N, D, Want          string
	}
	file, err := os.Open(os.Getenv("GOLEAN_CONSTANT_FLOAT_OBSERVERS"))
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
	observe := func(call func() (uint64, bool)) (text string) {
		defer func() {
			if p := recover(); p != nil {
				text = fmt.Sprintf("panic:%v", p)
			}
		}()
		bits, exact := call()
		return fmt.Sprintf("%d:%t", bits, exact)
	}
	exactRows := 0
	for i := 0; ; i++ {
		var c row
		if err := decoder.Decode(&c); err == io.EOF {
			t.Logf("pinned Float32Val and Float64Val matched %d rows; floatVal.ExactString matched %d rows", i, exactRows)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		n := parse(c.N)
		var x Value
		switch c.Tag {
		case 0:
			x = int64Val(n.Int64())
		case 1:
			x = intVal{n}
		case 2:
			x = ratVal{new(big.Rat).SetFrac(n, parse(c.D))}
		case 3:
			f := new(big.Float).SetPrec(uint(c.Precision)).SetInt(n)
			f.SetMantExp(f, c.Exp)
			x = floatVal{f}
		case 4:
			x = floatVal{new(big.Float).SetPrec(uint(c.Precision)).SetFloat64(math.Copysign(0, float64(n.Sign())))}
		case 5:
			x = floatVal{new(big.Float).SetPrec(uint(c.Precision)).SetInf(n.Sign() < 0)}
		case 6:
			x = unknownVal{}
		case 7:
			x = boolVal(true)
		}
		b32 := observe(func() (uint64, bool) {
			f, exact := Float32Val(x)
			return uint64(math.Float32bits(f)), exact
		})
		b64 := observe(func() (uint64, bool) {
			f, exact := Float64Val(x)
			return math.Float64bits(f), exact
		})
		exact := ""
		if f, ok := x.(floatVal); ok {
			exactRows++
			exact = f.ExactString()
		}
		got := b32 + "|" + b64 + "|" + exact
		if got != c.Want {
			t.Fatalf("row %d %+v: Go got %s, Lean got %s", i, c, got, c.Want)
		}
	}
}
