package constant

import (
	"encoding/gob"
	"errors"
	"fmt"
	"go/token"
	"io"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
)

type binaryOperand struct {
	Tag  int
	N, D string
	Exp  int
}

func binaryFixtureValue(c binaryOperand) Value {
	parse := func(s string) *big.Int {
		n, ok := new(big.Int).SetString(s, 10)
		if !ok {
			panic("invalid fixture integer")
		}
		return n
	}
	float := func(n *big.Int, e int) floatVal {
		f := new(big.Float).SetPrec(uint(max(1, n.BitLen()))).SetInt(n)
		f.SetMantExp(f, e)
		return floatVal{f}
	}
	n := parse(c.N)
	d := parse(c.D)
	switch c.Tag {
	case 0:
		return nil
	case 1:
		return unknownVal{}
	case 2:
		return boolVal(n.Sign() != 0)
	case 3:
		raw := make([]byte, int(d.Int64()))
		magnitude := n.Bytes()
		for i := range min(len(raw), len(magnitude)) {
			raw[i] = magnitude[len(magnitude)-1-i]
		}
		return MakeString(string(raw))
	case 4:
		return int64Val(n.Int64())
	case 5:
		return intVal{n}
	case 6:
		return ratVal{new(big.Rat).SetFrac(n, d.Abs(d))}
	case 7:
		return float(n, c.Exp)
	case 8:
		f := new(big.Float).SetPrec(512)
		if d.Sign() == 0 {
			return floatVal{f.SetFloat64(math.Copysign(0, float64(n.Sign())))}
		}
		return floatVal{f.SetInf(n.Sign() < 0)}
	case 9:
		return complexVal{int64Val(n.Int64()), int64Val(d.Int64())}
	case 10:
		return complexVal{ratVal{new(big.Rat).SetFrac(n, big.NewInt(3))}, ratVal{new(big.Rat).SetFrac(d, big.NewInt(5))}}
	default:
		return complexVal{float(n, c.Exp), float(d, -c.Exp)}
	}
}

func binaryFixtureDescribe(value Value) string {
	switch v := value.(type) {
	case nil:
		return "invalid"
	case unknownVal:
		return "unknown"
	case boolVal:
		return fmt.Sprintf("bool:%t", v)
	case *stringVal:
		raw := v.string()
		cells := make([]string, len(raw))
		for i := range len(raw) {
			cells[i] = strconv.Itoa(int(raw[i]))
		}
		return "text:" + strings.Join(cells, ",")
	case int64Val:
		return fmt.Sprintf("small:%d", v)
	case intVal:
		return "wide:" + v.val.String()
	case ratVal:
		return fmt.Sprintf("rat:%s/%s", v.val.Num(), v.val.Denom())
	case floatVal:
		return "float:" + v.val.Text('p', 0)
	case complexVal:
		return fmt.Sprintf("complex(%s,%s)", binaryFixtureDescribe(v.re), binaryFixtureDescribe(v.im))
	default:
		panic("unexpected carrier")
	}
}

func binaryFixtureObserve(op token.Token, x, y Value) (output string) {
	defer func() {
		if recover() != nil {
			output = "panic"
		}
	}()
	return binaryFixtureDescribe(BinaryOp(x, op, y))
}

func TestGoLeanBinaryOp(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CONSTANT_BINARY_OP"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	operators := []token.Token{token.ADD, token.SUB, token.MUL, token.QUO, token.QUO_ASSIGN, token.REM,
		token.AND, token.OR, token.XOR, token.AND_NOT, token.LAND, token.LOR, token.ILLEGAL}
	for i := 0; ; i++ {
		var c struct {
			Op   int
			X, Y binaryOperand
			Want string
		}
		if err := decoder.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no BinaryOp inputs")
			}
			t.Logf("pinned BinaryOp matched %d inputs", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if got := binaryFixtureObserve(operators[c.Op], binaryFixtureValue(c.X), binaryFixtureValue(c.Y)); got != c.Want {
			t.Fatalf("row %d operator %v, inputs %+v %+v: Go = %q, Lean = %q", i, operators[c.Op], c.X, c.Y, got, c.Want)
		}
	}
}
