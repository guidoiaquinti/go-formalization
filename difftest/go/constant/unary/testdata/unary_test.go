package constant

import (
	"encoding/gob"
	"fmt"
	"go/token"
	"io"
	"math/big"
	"os"
	"strings"
	"testing"
)

func TestGoLeanConstantUnary(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSTANT_UNARY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	input := func(tag int, n *big.Int, den int64) Value {
		switch tag {
		case 0:
			return MakeUnknown()
		case 1:
			return MakeBool(n.Sign() != 0)
		case 2:
			return MakeString("fixture")
		case 3:
			return makeInt(n)
		case 4:
			return ratVal{new(big.Rat).SetFrac(n, big.NewInt(den))}
		case 5:
			return floatVal{newFloat().SetRat(new(big.Rat).SetFrac(n, big.NewInt(den)))}
		default:
			return floatVal{newFloat().SetInf(n.Sign() < 0)}
		}
	}
	var render func(v Value) string
	render = func(v Value) string {
		switch x := v.(type) {
		case unknownVal:
			return "unknown"
		case boolVal:
			return fmt.Sprint("bool:", bool(x))
		case int64Val:
			return "small:" + x.ExactString()
		case intVal:
			return "large:" + x.ExactString()
		case ratVal:
			return "rat:" + x.val.String()
		case floatVal:
			if x.val.IsInf() {
				if x.val.Sign() < 0 {
					return "-inf"
				}
				return "inf"
			}
			r, _ := x.val.Rat(nil)
			return "float:" + r.String()
		case complexVal:
			return "complex:" + render(x.re) + ";" + render(x.im)
		default:
			t.Fatalf("unexpected result %T", v)
			return ""
		}
	}
	run := func(op token.Token, v Value, bits uint) (result string) {
		defer func() {
			if p := recover(); p != nil {
				if reason, ok := p.(string); ok && strings.HasPrefix(reason, "invalid unary operation ") {
					result = "panic"
				} else {
					panic(p)
				}
			}
		}()
		return render(UnaryOp(op, v, bits))
	}
	for row := 0; ; row++ {
		var c struct {
			Op, Tag, ImagTag, Bits int
			N                      string
			D, I, ID               int64
			Want                   string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned unary rows", row)
				return
			}
			t.Fatal(err)
		}
		n, ok := new(big.Int).SetString(c.N, 10)
		if !ok {
			t.Fatal("invalid integer", c.N)
		}
		v := input(c.Tag, n, c.D)
		if c.Tag == 7 {
			v = complexVal{input(4, n, c.D), input(c.ImagTag, big.NewInt(c.I), c.ID)}
		}
		op := [...]token.Token{token.ADD, token.SUB, token.XOR, token.NOT, token.AND}[c.Op]
		if got := run(op, v, uint(c.Bits)); got != c.Want {
			t.Fatalf("row %d %+v gave %s", row, c, got)
		}
	}
}
