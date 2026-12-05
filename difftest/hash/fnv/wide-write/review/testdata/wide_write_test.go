package fnv

import (
	"bytes"
	"testing"
)

func TestGoLeanFNVWideWriteReview(t *testing.T) {
	const high, low = 0x0123456789abcdef, 0xfedcba9876543210
	state64, state64a := sum64(low), sum64a(low)
	full64, full64a := state64, state64a
	state128, state128a := sum128{high, low}, sum128a{high, low}
	full128, full128a := state128, state128a
	read64 := func(s *sum64) func() [2]uint64 {
		return func() [2]uint64 { return [2]uint64{0, uint64(*s)} }
	}
	read64a := func(s *sum64a) func() [2]uint64 {
		return func() [2]uint64 { return [2]uint64{0, uint64(*s)} }
	}
	read128 := func(s *sum128) func() [2]uint64 {
		return func() [2]uint64 { return [2]uint64(*s) }
	}
	read128a := func(s *sum128a) func() [2]uint64 {
		return func() [2]uint64 { return [2]uint64(*s) }
	}
	var orderMismatches, carryMismatches int
	for _, test := range []struct {
		name      string
		write     func([]byte) (int, error)
		writeFull func([]byte) (int, error)
		state     func() [2]uint64
		full      func() [2]uint64
		first     [2]uint64
		last      [2]uint64
		swapped   [2]uint64
		noCarry   [2]uint64
	}{
		{
			"sum64.Write", state64.Write, full64.Write, read64(&state64), read64(&full64),
			[2]uint64{0, 0x65432111111111d1}, [2]uint64{0, 0x02c15600022b0606},
			[2]uint64{0, 0x9be098044ecfecd2}, [2]uint64{},
		},
		{
			"sum64a.Write", state64a.Write, full64a.Write, read64a(&state64a), read64a(&full64a),
			[2]uint64{0, 0x6544021111128f83}, [2]uint64{0, 0x9be098044ecfecd2},
			[2]uint64{0, 0x02c15600022b0606}, [2]uint64{},
		},
		{
			"sum128.Write", state128.Write, full128.Write, read128(&state128), read128(&full128),
			[2]uint64{0xfedcba987666664e, 0x9999999999999951}, [2]uint64{0xffffff6865dbf72c, 0xffffffffff917616},
			[2]uint64{0x0003fd1407dbf72d, 0x00000001a28c8e32}, [2]uint64{0xfedcba9876666515, 0x9999999999999951},
		},
		{
			"sum128a.Write", state128a.Write, full128a.Write, read128a(&state128a), read128a(&full128a),
			[2]uint64{0xfedcba995766664e, 0x99999999999aae8b}, [2]uint64{0x0003fd1407dbf72d, 0x00000001a28c8e32},
			[2]uint64{0xffffff6865dbf72c, 0xffffffffff917616}, [2]uint64{0xfedcba9957666515, 0x99999999999aae8b},
		},
	} {
		input := []byte{0xe1, 0x80, 0xff}
		initial := test.state()
		for _, stage := range []struct {
			part []byte
			want [2]uint64
		}{
			{nil, initial}, {input[:1], test.first}, {input[1:], test.last},
		} {
			n, err := test.write(stage.part)
			if n != len(stage.part) || err != nil || test.state() != stage.want {
				t.Fatalf("%s(%x) = (%d, %v), state %x, want (%d, nil), state %x",
					test.name, stage.part, n, err, test.state(), len(stage.part), stage.want)
			}
			if len(stage.part) == 1 && test.noCarry != [2]uint64{} && test.state() != test.noCarry {
				carryMismatches++
			}
		}
		if n, err := test.writeFull(input); n != len(input) || err != nil ||
			test.full() != test.last || !bytes.Equal(input, []byte{0xe1, 0x80, 0xff}) {
			t.Fatalf("%s one-shot write disagreed with the split write or changed input", test.name)
		}
		if test.full() != test.swapped {
			orderMismatches++
		}
	}
	if orderMismatches != 4 || carryMismatches != 2 {
		t.Fatalf("mutation mismatches = %d swapped recurrence orders and %d omitted carries", orderMismatches, carryMismatches)
	}
	t.Logf("mutation mismatches: swapped recurrence order %d, omitted carry %d", orderMismatches, carryMismatches)
}
