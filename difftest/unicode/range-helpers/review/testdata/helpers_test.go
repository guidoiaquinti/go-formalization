package unicode_test

import (
	"math"
	"testing"
	"unicode"
)

func TestGoLeanReviewRangeHelpers(t *testing.T) {
	check := func(want string, row ...int64) {
		t.Helper()
		if got := unicode.GoLeanRangeHelper(row); got != want {
			t.Fatalf("helper inputs %v gave %s, want %s", row, got, want)
		}
	}
	t.Run("is16 and is32 thresholds", func(t *testing.T) {
		for _, length := range []int64{18, 19} {
			for _, test := range []struct {
				mode, base int64
			}{{0, math.MaxUint16 - 151}, {1, math.MaxUint32 - 151}} {
				var ranges []int64
				for i := range length {
					lo := test.base + 8*i
					ranges = append(ranges, lo, lo+6, 3)
				}
				last := test.base + 8*(length-1)
				for _, c := range []struct {
					r    int64
					want string
				}{
					{test.base - 1, "false"},
					{test.base, "true"},
					{last - 1, "false"},
					{last + 2, "false"},
					{last + 3, "true"},
					{last + 6, "true"},
					{last + 7, "false"},
				} {
					check(c.want, append([]int64{test.mode, c.r, 0, length}, ranges...)...)
				}
			}
		}
	})
	t.Run("LatinOffset", func(t *testing.T) {
		spans := []int64{'A', 'C', 2, 0xfe, 0xff, 1, 0x100, 0x104, 2, 0x10000, 0x10004, 2}
		for _, test := range []struct {
			offset, r int64
			want      string
		}{
			{0, 'A', "true"},
			{1, 'A', "false"},
			{1, 0xff, "true"},
			{2, 0xff, "false"},
			{2, 0x101, "false"},
			{2, 0x104, "true"},
			{3, 0x104, "false"},
			{3, 0x10002, "true"},
			{3, 0x10003, "false"},
			{3, -1, "false"},
		} {
			check(test.want, append([]int64{2, test.r, test.offset, 3}, spans...)...)
		}
		check("panic", 2, -1, 0, -1)
	})
}
