package big_test

import (
	"math/big"
	"testing"
)

func TestGoLeanRatTextAliases(t *testing.T) {
	value := big.NewRat(5, 7)
	numerator, denominator := value.Num(), value.Denom()
	numerator.SetInt64(-5)
	denominator.SetInt64(11)
	if got := value.String(); got != "-5/11" {
		t.Fatalf("live references changed value to %s", got)
	}
	var zero big.Rat
	first, second := zero.Denom(), zero.Denom()
	first.SetInt64(9)
	if second.Int64() != 1 || zero.Denom().Int64() != 1 {
		t.Fatal("zero denominator references share storage")
	}
}
