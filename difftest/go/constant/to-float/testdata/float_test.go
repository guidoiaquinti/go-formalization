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

func TestGoLeanToFloat(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CONSTANT_TO_FLOAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decode := gob.NewDecoder(file)
	parse := func(raw string) *big.Int {
		n, ok := new(big.Int).SetString(raw, 10)
		if !ok {
			t.Fatalf("invalid integer %q", raw)
		}
		return n
	}
	for i := 0; ; i++ {
		var c struct {
			Tag, Mode int
			N, D      string
			Want      string
		}
		if err := decode.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no ToFloat inputs")
			}
			t.Logf("%d pinned ToFloat inputs", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var operand Value
		switch c.Tag {
		case 0:
			operand = int64Val(parse(c.N).Int64())
		case 1:
			operand = intVal{parse(c.N)}
		case 2:
			operand = ratVal{new(big.Rat).SetFrac(parse(c.N), parse(c.D))}
		case 3:
			operand = floatVal{new(big.Float).SetPrec(79).SetRat(new(big.Rat).SetFrac(parse(c.N), parse(c.D)))}
		case 4:
			operand = floatVal{new(big.Float).SetPrec(79).SetFloat64(math.Copysign(0, -1))}
		case 5:
			operand = floatVal{new(big.Float).SetPrec(79).SetInf(parse(c.N).Sign() < 0)}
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
		if got := observeToFloat(input, operand); got != c.Want {
			t.Fatalf("row %d tag %d mode %d: Go got %q, want %q", i, c.Tag, c.Mode, got, c.Want)
		}
	}
}

func observeToFloat(input, original Value) (out string) {
	defer func() {
		if fault := recover(); fault != nil {
			out = fmt.Sprintf("panic:%v", fault)
		}
	}()
	switch got := ToFloat(input).(type) {
	case unknownVal:
		return "unknown"
	case ratVal:
		prev, wasRat := original.(ratVal)
		return fmt.Sprintf("rat:%s/%s:%t", got.val.Num(), got.val.Denom(), wasRat && prev.val == got.val)
	case floatVal:
		prev, wasFloat := original.(floatVal)
		retained := wasFloat && prev.val == got.val
		if got.val.IsInf() {
			text := "+Inf"
			if got.val.Signbit() {
				text = "-Inf"
			}
			return fmt.Sprintf("float:%s:%d:%t:false", text, got.val.Prec(), retained)
		}
		terms, _ := got.val.Rat(nil)
		return fmt.Sprintf("float:%s/%s:%d:%t:%t", terms.Num(), terms.Denom(), got.val.Prec(),
			retained, got.val.Sign() == 0 && got.val.Signbit())
	default:
		return fmt.Sprintf("unexpected:%T", got)
	}
}
