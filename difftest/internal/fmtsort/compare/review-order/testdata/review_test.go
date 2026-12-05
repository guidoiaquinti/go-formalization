package fmtsort_test

import (
	"internal/fmtsort"
	"math"
	"reflect"
	"testing"
)

func TestGoLeanCompareOrderReview(t *testing.T) {
	nan := math.Float64frombits(0xfff8000000000037)
	type composite struct{ first, second int64 }
	cases := []struct {
		left, right any
		want        int
	}{
		{nan, math.Inf(-1), -1},
		{complex(nan, 2), complex(math.NaN(), 1), 1},
		{complex(1, 100), complex(2, -100), -1},
		{[2]int64{3, 5}, [2]int64{3, 7}, -1},
		{composite{3, 9}, composite{3, 7}, 1},
		{int64(7), uint64(7), -1},
	}
	for i, trial := range cases {
		if got := fmtsort.GoLeanCompare(reflect.ValueOf(trial.left), reflect.ValueOf(trial.right)); got != trial.want {
			t.Errorf("case %d: compare = %d, want %d", i, got, trial.want)
		}
	}
	ordinaryFloat := func(a, b float64) int {
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	}
	if ordinaryFloat(nan, math.Inf(-1)) == cases[0].want {
		t.Error("control accepted ordinary float comparison without a NaN branch")
	}
	firstOnly := func(a, b [2]int64) int {
		return fmtsort.GoLeanCompare(reflect.ValueOf(a[0]), reflect.ValueOf(b[0]))
	}
	if firstOnly(cases[3].left.([2]int64), cases[3].right.([2]int64)) == cases[3].want {
		t.Error("control accepted ignoring an array's second element after a tie")
	}
}
