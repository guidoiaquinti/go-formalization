package constant

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"testing"
)

func TestGoLeanToInt(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CONSTANT_TO_INT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decode := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c struct {
			Tag, Mode int
			N         string
			Extra     int
			Want      string
		}
		if err := decode.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no ToInt inputs")
			}
			t.Logf("%d pinned ToInt inputs", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		n, ok := new(big.Int).SetString(c.N, 10)
		if !ok {
			t.Fatalf("invalid fixture integer %q", c.N)
		}
		var operand Value
		var original *big.Int
		switch c.Tag {
		case 0:
			operand = int64Val(n.Int64())
		case 1:
			operand, original = intVal{n}, n
		case 2:
			r := new(big.Rat).SetFrac(n, big.NewInt(int64(c.Extra)))
			operand, original = ratVal{r}, r.Num()
		case 3:
			x := new(big.Float).SetPrec(uint(max(512, n.BitLen()))).SetInt(n)
			x.SetMantExp(x, c.Extra)
			operand = floatVal{x}
		case 4:
			operand = floatVal{new(big.Float).SetPrec(512).SetFloat64(math.Copysign(0, -1))}
		case 5:
			operand = floatVal{new(big.Float).SetPrec(512).SetInf(n.Sign() < 0)}
		case 6:
			operand = unknownVal{}
		case 7:
			operand = boolVal(true)
		}
		input := operand
		neutral := floatVal{new(big.Float).SetPrec(79).SetFloat64(math.Copysign(0, -1))}
		switch c.Mode {
		case 1:
			input = complexVal{operand, neutral}
		case 2:
			input = complexVal{operand, int64Val(1)}
		case 3:
			input = complexVal{complexVal{operand, int64Val(0)}, complexVal{neutral, int64Val(0)}}
		case 4:
			input = complexVal{operand, unknownVal{}}
		case 5:
			input = complexVal{operand, boolVal(true)}
		}
		if got := observeToInt(input, original); got != c.Want {
			t.Fatalf("row %d tag %d mode %d: Go got %q, want %q", i, c.Tag, c.Mode, got, c.Want)
		}
	}
}

func observeToInt(input Value, original *big.Int) (out string) {
	defer func() {
		if fault := recover(); fault != nil {
			out = fmt.Sprintf("panic:%v", fault)
		}
	}()
	switch got := ToInt(input).(type) {
	case unknownVal:
		return "unknown"
	case int64Val:
		return fmt.Sprintf("small:%d", got)
	case intVal:
		return fmt.Sprintf("wide:%s:%t", got.val, got.val == original)
	default:
		return fmt.Sprintf("unexpected:%T", got)
	}
}
