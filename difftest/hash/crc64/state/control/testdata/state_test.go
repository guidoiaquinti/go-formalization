package crc64

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func requireControlPanic(t *testing.T, operation func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("operation on typed nil digest returned normally")
		}
	}()
	operation()
}

func TestGoLeanCRC64StateControl(t *testing.T) {
	const word uint64 = 0x0123456789abcdef
	t.Run("New", func(t *testing.T) {
		for _, table := range []*Table{nil, new(Table), new(Table)} {
			first, second := New(table).(*digest), New(table).(*digest)
			if first == second || first.crc != 0 || second.crc != 0 ||
				first.tab != table || second.tab != table {
				t.Fatal("New must return a fresh zero digest with the exact selected table")
			}
			first.crc = word
			first.tab = nil
			if second.crc != 0 || second.tab != table {
				t.Fatal("mutation through one New result affected another")
			}
		}
	})
	t.Run("Size and BlockSize", func(t *testing.T) {
		for _, receiver := range []*digest{nil, {}, {crc: word, tab: new(Table)}} {
			if got := receiver.Size(); got != 8 {
				t.Fatalf("Size()=%d, want 8", got)
			}
			if got := receiver.BlockSize(); got != 1 {
				t.Fatalf("BlockSize()=%d, want 1", got)
			}
		}
	})
	t.Run("Reset", func(t *testing.T) {
		for _, table := range []*Table{nil, new(Table)} {
			receiver := &digest{crc: word, tab: table}
			receiver.Reset()
			if receiver.crc != 0 || receiver.tab != table {
				t.Fatal("Reset must clear the CRC while preserving the original table pointer")
			}
		}
		requireControlPanic(t, func() { (*digest)(nil).Reset() })
	})
	t.Run("Sum64", func(t *testing.T) {
		receiver := &digest{crc: word}
		if got := receiver.Sum64(); got != word || receiver.crc != word {
			t.Fatalf("Sum64 returned %#x or changed its receiver, want %#x", got, word)
		}
		requireControlPanic(t, func() { (*digest)(nil).Sum64() })
	})
	t.Run("Clone", func(t *testing.T) {
		for _, table := range []*Table{nil, new(Table)} {
			receiver := &digest{crc: word, tab: table}
			result, err := receiver.Clone()
			copied, ok := result.(*digest)
			if err != nil || !ok || copied == nil || copied == receiver ||
				copied.crc != word || copied.tab != table {
				t.Fatalf("Clone must return a distinct digest with the same checksum and table: %T, %v", result, err)
			}
			copied.crc = 0
			copied.tab = nil
			if receiver.crc != word || receiver.tab != table {
				t.Fatal("mutation through Clone affected its receiver")
			}
		}
		requireControlPanic(t, func() { (*digest)(nil).Clone() })
	})
	t.Run("Sum", func(t *testing.T) {
		receiver := &digest{crc: word}
		prefix := []byte{0xff, 0, 0x42}
		want := []byte{0xff, 0, 0x42, 0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef}
		if got := receiver.Sum(prefix); !bytes.Equal(got, want) ||
			!bytes.Equal(prefix, []byte{0xff, 0, 0x42}) || receiver.crc != word {
			t.Fatalf("Sum returned %x, changed prefix or receiver; want %x", got, want)
		}
		var zero digest
		if got := zero.Sum(nil); !bytes.Equal(got, make([]byte, 8)) {
			t.Fatalf("Sum(nil) on a zero digest returned %x, want eight zero bytes", got)
		}
		if littleEndian := binary.LittleEndian.AppendUint64(bytes.Clone(prefix), word); bytes.Equal(littleEndian, want) {
			t.Fatal("little-endian mutant unexpectedly matched the big-endian fixture")
		}
		requireControlPanic(t, func() { (*digest)(nil).Sum(prefix) })
	})
}
