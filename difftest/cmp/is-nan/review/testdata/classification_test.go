package cmp_test

import (
	"cmp"
	"math"
	"testing"
)

func TestGoLeanIsNaNReview(t *testing.T) {
	for _, c := range []struct {
		word uint32
		want bool
	}{
		{0xff800005, true},
		{0xffc00029, true},
		{0xff800000, false},
		{0x80000000, false},
		{1, false},
	} {
		if got := cmp.GoLeanReviewFloatIsNaN(math.Float32frombits(c.word)); got != c.want {
			t.Errorf("isNaN of float32 bits %08x = %t, want %t", c.word, got, c.want)
		}
	}
	if cmp.GoLeanReviewStringIsNaN("NaN") {
		t.Error("string spelling NaN must compare equal to itself")
	}
}
