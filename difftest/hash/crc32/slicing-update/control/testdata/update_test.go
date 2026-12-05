package crc32

import "testing"

func TestGoLeanCRC32SlicingUpdateControl(t *testing.T) {
	// Distinct rows expose the cutoff and group-count behavior that the
	// polynomial-generated tables can hide behind equivalent checksums.
	table := goLeanDistinctSlicingTable()
	const initial = 0x12345678
	for _, test := range []struct {
		size int
		want uint32
	}{
		{15, 0x039eed2c},
		{16, 0xbf879fe7},
		{17, 0x47948d8a},
		{24, 0xbf875fc7},
	} {
		data := make([]byte, test.size)
		for index := range data {
			data[index] = byte(index*19 + test.size)
		}
		if result := slicingUpdate(initial, &table, data); result != test.want {
			t.Fatalf("length %d: slicingUpdate returned %#x, want %#x", test.size, result, test.want)
		}
	}
}
