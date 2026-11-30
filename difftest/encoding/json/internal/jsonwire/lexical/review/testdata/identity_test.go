package jsonwire

import (
	"testing"
	"unsafe"
)

func TestGoLeanJSONWireLexicalIndependent(t *testing.T) {
	t.Run("literalReceipts", TestGoLeanJSONWireLexical)
	t.Run("sliceIdentity", func(t *testing.T) {
		storage := []byte{'a', 'b', ' ', '\t', 'x'}
		space := TrimSuffixWhitespace(storage[2:4])
		single := TrimSuffixByte(storage[3:4], '\t')
		for _, c := range []struct {
			got      []byte
			origin   *byte
			capacity int
		}{
			{space, &storage[2], 3},
			{single, &storage[3], 2},
			{TrimSuffixWhitespace(storage[3:3]), &storage[3], 2},
			{TrimSuffixByte(nil, 0), nil, 0},
		} {
			if len(c.got) != 0 || cap(c.got) != c.capacity || unsafe.SliceData(c.got) != c.origin {
				t.Fatalf("trim result has len %d, cap %d, and origin %p, want 0, %d, %p", len(c.got), cap(c.got), unsafe.SliceData(c.got), c.capacity, c.origin)
			}
		}
	})
}
