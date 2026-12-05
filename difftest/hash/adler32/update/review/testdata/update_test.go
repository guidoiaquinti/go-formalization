package adler32

import (
	"bytes"
	"testing"
)

func reviewChecksum(word digest, input []byte) digest {
	low, high := uint64(word&0xffff), uint64(word>>16)
	for _, b := range input {
		low = (low + uint64(b)) % 65521
		high = (high + low) % 65521
	}
	return digest(high<<16 | low)
}

func TestGoLeanAdler32UpdateReview(t *testing.T) {
	const raw digest = 0xffffffff
	if got := update(raw, nil); got != raw {
		t.Fatalf("empty update normalized raw digest: %#x", got)
	}
	for _, size := range []int{1, 3, 4, 5, 5551, 5552, 5553, 11107} {
		input := bytes.Repeat([]byte{0xff}, size)
		if got, want := update(raw, input), reviewChecksum(raw, input); got != want {
			t.Fatalf("update at length %d = %#x, want %#x", size, got, want)
		}
		state := raw
		n, err := state.Write(input)
		if n != size || err != nil || state != reviewChecksum(raw, input) ||
			!bytes.Equal(input, bytes.Repeat([]byte{0xff}, size)) {
			t.Fatalf("Write at length %d: n=%d err=%v state=%#x or source changed", size, n, err, state)
		}
		if got, want := Checksum(input), uint32(reviewChecksum(1, input)); got != want {
			t.Fatalf("Checksum at length %d = %#x, want %#x", size, got, want)
		}
	}
	var absent *digest
	defer func() {
		if recover() == nil {
			t.Fatal("Write on nil receiver must panic even for nil input")
		}
	}()
	absent.Write(nil)
}
