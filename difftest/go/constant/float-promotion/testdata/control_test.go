package constant

import (
	"math/big"
	"testing"
)

func TestGoLeanFloatPromotionControl(t *testing.T) {
	intPower := func(exponent uint) *big.Int { return new(big.Int).Lsh(big.NewInt(1), exponent) }
	t.Run("itof", func(t *testing.T) {
		lower := intPower(512)
		input := new(big.Int).Add(lower, big.NewInt(1))
		result := itof(intVal{input}).val
		got, accuracy := result.Int(nil)
		if result.Prec() != 512 || result.Mode() != big.ToNearestEven || accuracy != big.Exact || got.Cmp(lower) != 0 {
			t.Fatal("itof did not select the lower even significand at precision 512")
		}
		mutant := new(big.Float).SetPrec(512).SetMode(big.ToNearestAway).SetInt(input)
		mutated, accuracy := mutant.Int(nil)
		upper := new(big.Int).Add(lower, big.NewInt(2))
		if accuracy != big.Exact || mutated.Cmp(upper) != 0 || mutated.Cmp(got) == 0 {
			t.Fatal("integer ties-away mutant did not differ from the lower even result")
		}
		t.Log("itof rounded 2^512+1 to 2^512; ties-away chose 2^512+2")
	})
	t.Run("rtof", func(t *testing.T) {
		denominator := intPower(512)
		one := big.NewRat(1, 1)
		mid := new(big.Rat).SetFrac(new(big.Int).Add(denominator, big.NewInt(1)), denominator)
		result := rtof(ratVal{mid}).val
		got, accuracy := result.Rat(nil)
		if result.Prec() != 512 || result.Mode() != big.ToNearestEven || accuracy != big.Exact || got.Cmp(one) != 0 {
			t.Fatal("rtof did not select one at the midpoint above it")
		}
		mutant := new(big.Float).SetPrec(512).SetMode(big.ToNearestAway).SetRat(mid)
		mutated, accuracy := mutant.Rat(nil)
		upper := new(big.Rat).Add(one, new(big.Rat).SetFrac(big.NewInt(1), intPower(511)))
		if accuracy != big.Exact || mutated.Cmp(upper) != 0 || mutated.Cmp(got) == 0 {
			t.Fatal("rational ties-away mutant did not differ from the lower even result")
		}

		// The grid spacing at 1/3 is 2^-513. The scaled quotient has
		// remainder two when divided by three, so it rounds upward.
		scale := intPower(513)
		numerator := new(big.Int).Quo(new(big.Int).Add(scale, big.NewInt(1)), big.NewInt(3))
		want := new(big.Rat).SetFrac(numerator, scale)
		third, accuracy := rtof(ratVal{big.NewRat(1, 3)}).val.Rat(nil)
		if accuracy != big.Exact || third.Cmp(want) != 0 {
			t.Fatal("rtof rounded 1/3 to the wrong 512-bit grid point")
		}
		t.Log("rtof rounded the midpoint above one down and 1/3 up; ties-away chose the next value above one")
	})
}
