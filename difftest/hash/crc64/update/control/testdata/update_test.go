package crc64

import (
	"bytes"
	"testing"
)

// Divide each bit directly in reflected order. This oracle has no table
// lookups, slicing helper or length-based branch.
func controlCRC(initial, polynomial uint64, data []byte) uint64 {
	crc := ^initial
	for _, value := range data {
		for bit := range 8 {
			feedback := (crc ^ uint64(value>>bit)) & 1
			crc = (crc >> 1) ^ (polynomial & (0 - feedback))
		}
	}
	return ^crc
}

func TestGoLeanCRC64UpdateControl(t *testing.T) {
	const initial uint64 = 0x0123456789abcdef
	t.Run("boundaries and equal-content tables", func(t *testing.T) {
		for _, polynomial := range []uint64{ISO, ECMA, ECMA ^ 1} {
			published := MakeTable(polynomial)
			beforeTable := *published
			clone := beforeTable
			if &clone == published || clone != *published {
				t.Fatal("copy fixture must have identical table contents at a distinct address")
			}
			for _, table := range []*Table{published, &clone} {
				for _, count := range []int{8, 9, 63, 64, 2047, 2048} {
					data := make([]byte, count)
					for i := range data {
						data[i] = byte(i*113 + i/7 + 0xa5)
					}
					before := bytes.Clone(data)
					want := controlCRC(initial, polynomial, data)
					if private, public := update(initial, table, data), Update(initial, table, data); private != want || public != want {
						t.Fatalf("poly=%#x len=%d distinct=%t: update=%#x, Update=%#x, want %#x",
							polynomial, count, table != published, private, public, want)
					}
					if got, wantSum := Checksum(data, table), controlCRC(0, polynomial, data); got != wantSum {
						t.Fatalf("poly=%#x len=%d: Checksum=%#x, want %#x", polynomial, count, got, wantSum)
					}
					d := digest{crc: initial, tab: table}
					n, err := d.Write(data)
					if n != count || err != nil || d.crc != want || d.tab != table ||
						!bytes.Equal(data, before) || *table != beforeTable {
						t.Fatalf("poly=%#x len=%d: Write=(%d,%v), crc=%#x, want %#x and unmodified input and table",
							polynomial, count, n, err, d.crc, want)
					}
				}
			}
		}
	})

	t.Run("custom caller table byte recurrence", func(t *testing.T) {
		// Choose the first input byte so the complemented initial word
		// selects index 0x3f. The next input selects a different sparse slot.
		table := &Table{0x3f: 0xdeadbeef37515070, 0x62: 0x13579bdf2468ace0}
		const seed uint64 = 0x0123456789abcdef
		const firstByte byte = 0x2f
		const firstState uint64 = 0x21ac9daa50d8fbbd
		const secondByte byte = 0x20
		const secondState uint64 = 0xec7637428e38741b
		if got := update(seed, table, []byte{firstByte}); got != firstState {
			t.Fatalf("first sparse table update=%#x, want %#x", got, firstState)
		}
		data := []byte{firstByte, secondByte}
		if got := Update(seed, table, data); got != secondState {
			t.Fatalf("two sparse table updates=%#x, want %#x", got, secondState)
		}
		d := digest{crc: seed, tab: table}
		if n, err := d.Write(data); err != nil || n != 2 || d.crc != secondState || d.tab != table {
			t.Fatalf("sparse table Write=(%d,%v), crc=%#x, want %#x", n, err, d.crc, secondState)
		}
		if n, err := d.Write(nil); err != nil || n != 0 || d.crc != secondState || d.tab != table {
			t.Fatal("empty Write must preserve state and return zero, nil")
		}
	})
}
