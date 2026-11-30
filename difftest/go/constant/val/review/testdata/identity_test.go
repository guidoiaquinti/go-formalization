package constant

import (
	"math/big"
	"testing"
)

func TestGoLeanValIdentityControl(t *testing.T) {
	i, r, f := big.NewInt(7), big.NewRat(3, 5), new(big.Float).SetPrec(40).SetFloat64(1.25)
	a, b, c := intVal{i}, ratVal{r}, floatVal{f}
	Val(a).(*big.Int).SetInt64(17)
	Val(b).(*big.Rat).SetFrac64(-11, 3)
	Val(c).(*big.Float).SetFloat64(-2.5)
	if a.val != i || i.Int64() != 17 || b.val != r || r.RatString() != "-11/3" ||
		c.val != f || f.Text('f', 1) != "-2.5" || f.Prec() != 40 {
		t.Fatal("Val did not return the retained numeric backing")
	}
	for _, v := range []Value{intVal{}, ratVal{}, floatVal{}} {
		if Val(v) == nil {
			t.Fatalf("lost typed nil for %T", v)
		}
	}
	for _, v := range []Value{nil, unknownVal{}, complexVal{int64Val(3), int64Val(4)}} {
		if Val(v) != nil {
			t.Fatalf("expected nil interface for %T", v)
		}
	}
}
