package crc32

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func goLeanNormalCRC32(initial, poly uint32, data []byte) uint32 {
	divisor := bits.Reverse32(poly)
	remainder := bits.Reverse32(^initial)
	for _, b := range data {
		remainder ^= uint32(bits.Reverse8(b)) << 24
		for range 8 {
			top := remainder >> 31
			remainder = (remainder << 1) ^ ((0 - top) & divisor)
		}
	}
	return ^bits.Reverse32(remainder)
}

func goLeanSlicingReference(crc uint32, table *slicing8Table, payload []byte) uint32 {
	state := ^crc
	groups := 0
	if len(payload) >= 16 {
		groups = (len(payload) - 1) / 8
	}
	for offset := 0; offset < groups*8; offset += 8 {
		input := payload[offset : offset+8]
		mixed := uint64(state ^ binary.LittleEndian.Uint32(input))
		var next uint32
		for lane, place := 0, uint64(1); lane < 4; lane, place = lane+1, place*256 {
			next ^= table[7-lane][(mixed/place)%256]
		}
		for lane := 4; lane < 8; lane++ {
			next ^= table[7-lane][input[lane]]
		}
		state = next
	}
	for _, b := range payload[groups*8:] {
		state = table[0][(state%256)^uint32(b)] ^ (state / 256)
	}
	return ^state
}

func goLeanDistinctSlicingTable() slicing8Table {
	var table slicing8Table
	for row := range table {
		for column := range table[row] {
			table[row][column] = uint32(row+1)*0x01020304 ^ uint32(column)*0x01010101
		}
	}
	return table
}

func TestGoLeanCRC32SlicingUpdate(t *testing.T) {
	var rows strings.Builder
	distinct := goLeanDistinctSlicingTable()
	observe := func(mode int, poly, crc uint32, input []byte) {
		t.Helper()
		var table *slicing8Table
		want := crc
		switch mode {
		case 1:
			table = slicingMakeTable(poly)
			want = goLeanNormalCRC32(crc, poly, input)
		case 2:
			table = &distinct
			want = goLeanSlicingReference(crc, table, input)
		}
		var beforeTable slicing8Table
		if table != nil {
			beforeTable = *table
		}
		beforeInput := bytes.Clone(input)
		result := func() (out string) {
			defer func() {
				if recover() != nil {
					out = "panic"
				}
			}()
			return strconv.FormatUint(uint64(slicingUpdate(crc, table, input)), 10)
		}()
		expected := strconv.FormatUint(uint64(want), 10)
		if mode == 0 && len(input) != 0 {
			expected = "panic"
		}
		if result != expected || !bytes.Equal(input, beforeInput) || (table != nil && *table != beforeTable) {
			t.Fatalf("mode=%d poly=%#x crc=%#x data=%x: got %s want %s or modified input",
				mode, poly, crc, beforeInput, result, expected)
		}
		fmt.Fprintf(&rows, "%d %d %d", mode, poly, crc)
		for _, b := range beforeInput {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|%s\n", result)
	}
	for _, length := range []int{0, 1, 15, 16} {
		observe(0, 0, 0x81234567, make([]byte, length))
	}
	for _, length := range []int{0, 1, 7, 8, 9, 15, 16, 17, 23, 24, 25, 31, 32, 63, 64} {
		input := make([]byte, length)
		for i := range input {
			input[i] = byte(19*i + length)
		}
		for _, poly := range []uint32{0, IEEE, Castagnoli, Koopman, math.MaxUint32} {
			observe(1, poly, uint32(length)*0x01030507, input)
		}
		observe(2, 0, 0x12345678, input)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17_000 {
			poly := rng.Uint32()
			if i%2 == 0 {
				poly = IEEE
			}
			input := make([]byte, rng.IntN(97))
			for j := range input {
				input[j] = byte(rng.Uint32())
			}
			mode := 1
			if i%3 == 2 {
				mode = 2
			}
			observe(mode, poly, rng.Uint32(), input)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC32_SLICING_UPDATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
