package fnv

import (
	"bytes"
	"testing"
)

func TestGoLeanFNVStateReview(t *testing.T) {
	word32 := uint32(0xdeadbeef)
	word64 := uint64(0xfedcba9876543210)
	s32, s32a := sum32(word32), sum32a(word32)
	s64, s64a := sum64(word64), sum64a(word64)
	var truncations int
	for _, test := range []struct {
		name      string
		read      func() uint64
		raw       func() uint64
		want      uint64
		shortMask uint64
	}{
		{"sum32.Sum32", func() uint64 { return uint64(s32.Sum32()) }, func() uint64 { return uint64(s32) }, uint64(word32), 0xffff},
		{"sum32a.Sum32", func() uint64 { return uint64(s32a.Sum32()) }, func() uint64 { return uint64(s32a) }, uint64(word32), 0xffff},
		{"sum64.Sum64", s64.Sum64, func() uint64 { return uint64(s64) }, word64, 0xffffffff},
		{"sum64a.Sum64", s64a.Sum64, func() uint64 { return uint64(s64a) }, word64, 0xffffffff},
	} {
		first, second := test.read(), test.read()
		if first != test.want || second != test.want || test.raw() != test.want {
			t.Fatalf("%s changed or returned the wrong raw state", test.name)
		}
		if first != test.want&test.shortMask {
			truncations++
		}
	}

	var wrongOrder int
	left, leftFull := sum32(word32), sum32(word32)
	right, rightFull := sum32a(word32), sum32a(word32)
	for _, test := range []struct {
		name      string
		write     func([]byte) (int, error)
		writeFull func([]byte) (int, error)
		raw       func() uint32
		rawFull   func() uint32
		first     uint32
		final     uint32
		swapped   uint32
	}{
		{"sum32.Write", left.Write, leftFull.Write, func() uint32 { return uint32(left) }, func() uint32 { return uint32(leftFull) }, 0x7a8392bd, 0x185f29e9, 0x709798a5},
		{"sum32a.Write", right.Write, rightFull.Write, func() uint32 { return uint32(right) }, func() uint32 { return uint32(rightFull) }, 0xfa82c8bd, 0x709798a5, 0x185f29e9},
	} {
		input := []byte{0x80, 0xff, 0x01}
		for _, stage := range []struct {
			part []byte
			want uint32
		}{
			{nil, word32},
			{input[:1], test.first},
			{input[1:], test.final},
		} {
			n, err := test.write(stage.part)
			if n != len(stage.part) || err != nil || test.raw() != stage.want {
				t.Fatalf("%s(%x) = (%d, %v), state %#x, want (%d, nil), state %#x",
					test.name, stage.part, n, err, test.raw(), len(stage.part), stage.want)
			}
		}
		if n, err := test.writeFull(input); n != len(input) || err != nil ||
			test.rawFull() != test.final || !bytes.Equal(input, []byte{0x80, 0xff, 0x01}) {
			t.Fatalf("%s one-shot write disagreed with the split write or changed input", test.name)
		}
		if test.rawFull() != test.swapped {
			wrongOrder++
		}
	}
	if truncations != 4 || wrongOrder != 2 {
		t.Fatalf("mutation mismatches = %d truncations and %d swapped recurrence orders", truncations, wrongOrder)
	}
	t.Logf("mutation mismatches: truncated accessors %d, swapped write order %d", truncations, wrongOrder)
}
