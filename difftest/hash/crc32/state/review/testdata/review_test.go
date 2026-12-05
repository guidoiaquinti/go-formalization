package crc32

import (
	"bytes"
	"testing"
)

func TestGoLeanCRC32Independent(t *testing.T) {
	table := new(Table)
	d := digest{crc: 0x80ff001a, tab: table}
	var nilDigest *digest
	if d.Size() != 4 || nilDigest.Size() != 4 {
		t.Fatal("Size must return four with either receiver")
	}
	if d.BlockSize() != 1 || nilDigest.BlockSize() != 1 {
		t.Fatal("BlockSize must return one with either receiver")
	}
	if d.Sum32() != 0x80ff001a || d.tab != table {
		t.Fatal("Sum32 changed the raw word or table")
	}

	backing := []byte{19, 20, 21, 22, 23, 24}
	sum := d.Sum(backing[:2])
	want := []byte{19, 20, 0x80, 0xff, 0, 0x1a}
	if !bytes.Equal(sum, want) || &sum[0] != &backing[0] {
		t.Fatalf("Sum exact fit = %x, want reused %x", sum, want)
	}
	before := bytes.Clone(backing)
	sum = d.Sum(backing[:1:4])
	if got := []byte{19, 0x80, 0xff, 0, 0x1a}; !bytes.Equal(sum, got) ||
		&sum[0] == &backing[0] || !bytes.Equal(backing, before) {
		t.Fatal("Sum growth changed prior backing or lost the prefix")
	}
	func() {
		defer func() {
			if recover() == nil || !bytes.Equal(backing, before) {
				t.Fatal("Sum on nil must panic before modifying backing")
			}
		}()
		nilDigest.Sum(backing[:1])
	}()
	if d.crc != 0x80ff001a || d.tab != table {
		t.Fatal("a read-only operation changed the receiver")
	}
	d.Reset()
	if d.crc != 0 || d.tab != table {
		t.Fatal("Reset must clear the word and retain the original table")
	}
}
