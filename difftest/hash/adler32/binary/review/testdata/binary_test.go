package adler32

import (
	"bytes"
	"testing"
)

func TestGoLeanAdler32BinaryReview(t *testing.T) {
	state := digest(0x0102feff)
	prefix := make([]byte, 1, 12)
	prefix[0] = 0xff
	appended, err := state.AppendBinary(prefix)
	want := []byte{0xff, 'a', 'd', 'l', 1, 1, 2, 0xfe, 0xff}
	if err != nil || !bytes.Equal(appended, want) || &appended[0] != &prefix[0] {
		t.Fatalf("AppendBinary = %x, %v; want an in-place append of %x", appended, err, want)
	}
	headerRoom := make([]byte, 1, 5)
	headerRoom[0] = 0xff
	grown, err := state.AppendBinary(headerRoom)
	if err != nil || !bytes.Equal(grown, want) || &grown[0] == &headerRoom[0] ||
		!bytes.Equal(headerRoom[:cap(headerRoom)], want[:5]) {
		t.Fatal("AppendBinary must write the header into the original backing before growing for the word")
	}
	func() {
		var absent *digest
		defer func() {
			if recover() == nil || !bytes.Equal(headerRoom[:cap(headerRoom)], want[:5]) {
				t.Fatal("AppendBinary must preserve the header write even when a nil receiver panics")
			}
		}()
		clear(headerRoom[1:cap(headerRoom)])
		absent.AppendBinary(headerRoom)
	}()
	marshaled, err := state.MarshalBinary()
	if err != nil || !bytes.Equal(marshaled, want[1:]) {
		t.Fatalf("MarshalBinary = %x, %v", marshaled, err)
	}
	if decoded := digest(0); decoded.UnmarshalBinary(marshaled) != nil || decoded != state {
		t.Fatal("UnmarshalBinary did not restore the full word")
	}
	if err := state.UnmarshalBinary([]byte("bad\x01")); err == nil ||
		err.Error() != "hash/adler32: invalid hash state identifier" || state != 0x0102feff {
		t.Fatalf("invalid identifier should win over invalid size and leave the digest intact: %v", err)
	}
	if err := state.UnmarshalBinary([]byte("adl\x01")); err == nil ||
		err.Error() != "hash/adler32: invalid hash state size" || state != 0x0102feff {
		t.Fatalf("valid identifier and short input should leave the digest intact: %v", err)
	}

	summed := state.Sum(prefix[:1:1])
	if !bytes.Equal(summed, []byte{0xff, 1, 2, 0xfe, 0xff}) ||
		&summed[0] == &prefix[0] || state != 0x0102feff {
		t.Fatal("Sum must append the big-endian word after allocating for an exact-length prefix")
	}
	func() {
		var absent *digest
		before := bytes.Clone(prefix[:cap(prefix)])
		defer func() {
			if recover() == nil || !bytes.Equal(prefix[:cap(prefix)], before) {
				t.Fatal("Sum on a nil receiver must panic before changing the backing array")
			}
		}()
		absent.Sum(prefix)
	}()
	copyOfState, err := state.Clone()
	clone, ok := copyOfState.(*digest)
	if err != nil || !ok || clone == &state || *clone != state {
		t.Fatal("Clone must allocate a distinct digest containing the same word")
	}
	clone.Reset()
	if state != 0x0102feff {
		t.Fatal("resetting the clone changed the original")
	}
	first, second := New(), New()
	first.Write([]byte("x"))
	if first == second || first.Sum32() == 1 || second.Sum32() != 1 {
		t.Fatal("New must return a fresh digest initialized to one")
	}
}
