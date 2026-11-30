package constant

import (
	"encoding/gob"
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
	"testing"
)

type arithmeticOperand struct {
	Tag         int
	Numerator   string
	Denominator int64
}

func TestGoLeanExactArithmetic(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSTANT_ARITHMETIC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	value := func(op arithmeticOperand) Value {
		if op.Tag == 2 {
			return MakeUnknown()
		}
		n, ok := new(big.Int).SetString(op.Numerator, 10)
		if !ok {
			t.Fatal("bad operand", op)
		}
		if op.Tag == 1 {
			return makeRat(new(big.Rat).SetFrac(n, big.NewInt(op.Denominator)))
		}
		return makeInt(n)
	}
	render := func(op func(Value, Value) Value, a, b Value) (observed string) {
		defer func() {
			if p := recover(); p != nil {
				if p != "division by zero" {
					panic(p)
				}
				observed = "panic:division by zero"
			}
		}()
		switch r := op(a, b).(type) {
		case unknownVal:
			return "unknown"
		case int64Val:
			return "small:" + r.ExactString()
		case intVal:
			return "large:" + r.ExactString()
		case ratVal:
			return fmt.Sprintf("rational:%s/%s", r.val.Num(), r.val.Denom())
		default:
			t.Fatalf("unexpected result type %T", r)
			return ""
		}
	}
	for row := 0; ; row++ {
		var c struct {
			Left, Right arithmeticOperand
			Want        string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned arithmetic rows per operation", row)
				return
			}
			t.Fatal(err)
		}
		a, b := value(c.Left), value(c.Right)
		actual := []string{render(add, a, b), render(sub, a, b), render(mul, a, b), render(quo, a, b)}
		if got := strings.Join(actual, "|"); got != c.Want {
			t.Fatalf("row %d %+v gave %q", row, c, got)
		}
	}
}
