package gob

import (
	"errors"
	"math"
	"testing"
)

type leanReviewFloatOverflow struct{}

func (*leanReviewFloatOverflow) Error() string { return "typed nil reviewer sentinel" }

func TestGoLeanFloat32FromBitsReview(t *testing.T) {
	sentinel := errors.New("reviewer sentinel")
	var typedNil error = (*leanReviewFloatOverflow)(nil)
	for _, c := range []struct {
		word, bits uint64
		wantPanic  bool
		err        error
	}{
		{0xffffffdfffffef47, 0x47efffffdfffffff, false, sentinel},
		{0x000000e0ffffef47, 0x47efffffe0000000, false, sentinel},
		{0x000000e0ffffefc7, 0xc7efffffe0000000, false, sentinel},
		{0x010000e0ffffef47, 0, true, sentinel},
		{0x010000e0ffffefc7, 0, true, typedNil},
		{0xffffffffffffef7f, 0, true, nil},
		{0x000000000000f07f, 0x7ff0000000000000, false, sentinel},
		{0x000000000000f0ff, 0xfff0000000000000, false, sentinel},
		{0x710000000000f0ff, 0xfff0000000000071, false, sentinel},
		{0x0100000000000080, 0x8000000000000001, false, sentinel},
		{0x010000000000f03f, 0x3ff0000000000001, false, sentinel},
	} {
		var recovered any
		bits := func() uint64 {
			defer func() { recovered = recover() }()
			return math.Float64bits(float32FromBits(c.word, c.err))
		}()
		if c.wantPanic {
			if wrapper, ok := recovered.(gobError); !ok || wrapper.err != c.err {
				t.Fatalf("word %016x recovered %#v, want gobError containing original error", c.word, recovered)
			}
		} else if recovered != nil || bits != c.bits {
			t.Fatalf("word %016x returned %016x and panic %#v, want %016x without panic", c.word, bits, recovered, c.bits)
		}
	}
	t.Log("11 independent cutoff, recovery, and unchanged-bit cases passed")
}
