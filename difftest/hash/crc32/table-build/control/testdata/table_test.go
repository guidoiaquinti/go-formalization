package crc32

import "testing"

func TestGoLeanCRC32TableBuildControl(t *testing.T) {
	t.Run("overwrite including the last entry", func(t *testing.T) {
		var table Table
		for i := range table {
			table[i] = 0xbaadbaad
		}
		simplePopulateTable(IEEE, &table)
		if table[0] != 0 || table[255] != 0x2d02ef8d {
			t.Fatalf("table endpoints = (%#x, %#x), want (0, 0x2d02ef8d)", table[0], table[255])
		}
		simplePopulateTable(0, &table)
		for index, value := range table {
			if value != 0 {
				t.Fatalf("repopulation with the zero polynomial left nonzero entry %d: %#x", index, value)
			}
		}
	})

	t.Run("slicing advances rather than copying the base row", func(t *testing.T) {
		table := slicingMakeTable(IEEE)
		for _, test := range []struct {
			row  int
			want uint32
		}{
			{0, 0x98d220bc},
			{1, 0xc24f2d87},
			{7, 0x6bb8c590},
		} {
			if got := table[test.row][0x42]; got != test.want {
				t.Fatalf("slicing row %d index 0x42 = %#x, want %#x", test.row, got, test.want)
			}
		}
		another := slicingMakeTable(IEEE)
		table[0][0x42] ^= 1
		if another[0][0x42] != 0x98d220bc {
			t.Fatal("two slicing tables shared backing storage")
		}
	})
}
