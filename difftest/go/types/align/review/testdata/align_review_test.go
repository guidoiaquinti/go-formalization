package types

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
)

func reviewAlignResult(x, a int64) (value int64, raised any) {
	defer func() { raised = recover() }()
	return align(x, a), nil
}

func TestGoLeanTypesAlignReview(t *testing.T) {
	const high = int64(math.MaxInt64)
	const low = int64(math.MinInt64)
	roundDownFailures, saturationFailures := 0, 0
	for _, c := range []struct{ x, a, want int64 }{
		{0, 8, 0}, {9, 8, 16}, {16, 8, 16}, {high, 1, high},
		{high - 1, 2, high - 1}, {high, 2, low},
		{high - 3, 4, high - 3}, {high - 2, 4, low},
		{high - 7, 8, high - 7}, {high - 6, 8, low}, {high, 8, low},
	} {
		got, raised := reviewAlignResult(c.x, c.a)
		if raised != nil || got != c.want {
			t.Errorf("align(%d,%d) = %d, panic=%v, want %d", c.x, c.a, got, raised, c.want)
		}
		if c.x/c.a*c.a != c.want {
			roundDownFailures++
		}
		saturated := got
		if saturated < 0 {
			saturated = high
		}
		if saturated != c.want {
			saturationFailures++
		}
	}
	negativeGuardFailures, unlimitedPowerFailures := 0, 0
	for _, c := range []struct{ x, a int64 }{
		{-1, 1}, {low, 8}, {7, -8}, {7, 0}, {7, 3}, {7, 7}, {7, 16}, {high, high},
	} {
		_, raised := reviewAlignResult(c.x, c.a)
		if msg, ok := raised.(string); !ok || !strings.HasSuffix(filepath.ToSlash(msg), "/go/types/sizes.go:341: assertion failed") {
			t.Errorf("align(%d,%d) panicked with %T %v, want pinned assertion", c.x, c.a, raised, raised)
		}
		powerOfTwo := c.a > 0 && c.a&(c.a-1) == 0
		if powerOfTwo && c.a <= 8 {
			negativeGuardFailures++
		}
		if c.x >= 0 && powerOfTwo {
			unlimitedPowerFailures++
		}
	}
	if roundDownFailures != 5 || saturationFailures != 4 ||
		negativeGuardFailures != 2 || unlimitedPowerFailures != 1 {
		t.Fatalf("mutation failures: round down %d, saturation %d, allow negatives %d, unlimited powers %d",
			roundDownFailures, saturationFailures, negativeGuardFailures, unlimitedPowerFailures)
	}
	t.Logf("19 controls passed; mutations failed %d, %d, %d and %d.",
		roundDownFailures, saturationFailures, negativeGuardFailures, unlimitedPowerFailures)
}
