package suffixarray

import (
	"bytes"
	"slices"
	"testing"
)

func TestGoLeanReadSliceControl(t *testing.T) {
	// Signed varint size 14, zero padding, then unsigned 129, 4 and 0.
	chunk := []byte{28, 0, 0, 0, 0, 0, 0, 0, 0, 0, 129, 1, 4, 0, 0x5a}
	initial := []int32{11, 12, 13, 14, 15}
	want := []int32{129, 4, 0, 14, 15}
	read := func(clearDestination bool) []int32 {
		dst := slices.Clone(initial)
		if clearDestination {
			clear(dst)
		}
		r := bytes.NewReader(chunk)
		n, err := readSlice(r, make([]byte, bufSize), ints{int32: dst}, 130)
		if n != 3 || err != nil || r.Len() != 1 {
			t.Fatalf("count=%d err=%v unread=%d, want 3, nil, 1", n, err, r.Len())
		}
		return dst
	}
	if got := read(false); !slices.Equal(got, want) {
		t.Fatalf("Go destination=%v, want %v", got, want)
	}
	if got := read(true); !slices.Equal(got, []int32{129, 4, 0, 0, 0}) || slices.Equal(got, want) {
		t.Fatalf("clearing mutant destination=%v, expected prefix match and suffix mismatch", got)
	}
	t.Log("Go matched; clearing destination before decode changed two untouched slots")
}
