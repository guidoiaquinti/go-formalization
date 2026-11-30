package constant

import (
	"math/big"
	"testing"
)

func TestGoLeanToFloatControl(t *testing.T) {
	lower := new(big.Int).Lsh(big.NewInt(1), 4095)
	lastRational := new(big.Int).Sub(lower, big.NewInt(1))
	if result, ok := ToFloat(intVal{lastRational}).(ratVal); !ok ||
		!result.val.IsInt() || result.val.Num().Cmp(lastRational) != 0 {
		t.Fatal("4095-bit integer did not remain an exact rational")
	}

	halfStep := new(big.Int).Lsh(big.NewInt(1), 3583)
	upper := new(big.Int).Add(lower, new(big.Int).Lsh(big.NewInt(1), 3584))
	midpoint := new(big.Int).Add(lower, halfStep)
	result := ToFloat(intVal{midpoint})
	got, ok := result.(floatVal)
	if !ok || got.val.Prec() != 512 {
		t.Fatalf("4096-bit midpoint returned %T or incorrect precision", result)
	}
	value, accuracy := got.val.Int(nil)
	if accuracy != big.Exact || value.Cmp(lower) != 0 {
		t.Fatal("nearest-even did not select the lower even significand")
	}
	mutant := new(big.Float).SetPrec(512).SetMode(big.ToNearestAway).SetInt(midpoint)
	mutatedValue, accuracy := mutant.Int(nil)
	if accuracy != big.Exact || mutatedValue.Cmp(upper) != 0 || mutatedValue.Cmp(value) == 0 {
		t.Fatal("ties-away mutant did not select the distinguishable upper value")
	}
	t.Log("4095-bit input remained rational; nearest-even chose lower and ties-away mutant chose upper")
}
