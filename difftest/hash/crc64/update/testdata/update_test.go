package crc64

import (
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func goLeanNormalCRC(initial, poly uint64, data []byte) uint64 {
	divisor := bits.Reverse64(poly)
	remainder := bits.Reverse64(^initial)
	for _, b := range data {
		remainder ^= uint64(bits.Reverse8(b)) << 56
		for range 8 {
			top := remainder >> 63
			remainder = (remainder << 1) ^ ((0 - top) & divisor)
		}
	}
	return ^bits.Reverse64(remainder)
}

func TestGoLeanCrc64Update(t *testing.T) {
	var rows strings.Builder
	observe := func(poly, initial uint64, data []byte, copyTable bool) {
		table := MakeTable(poly)
		if copyTable {
			local := *table
			table = &local
		}
		want := goLeanNormalCRC(initial, poly, data)
		wantChecksum := goLeanNormalCRC(0, poly, data)
		direct := update(initial, table, data)
		public := Update(initial, table, data)
		checksum := Checksum(data, table)
		d := digest{crc: initial, tab: table}
		n, err := d.Write(data)
		if direct != want || public != want || checksum != wantChecksum ||
			d.crc != want || d.tab != table || n != len(data) || err != nil {
			t.Fatalf("poly=%#x initial=%#x length=%d: update=%#x Update=%#x Checksum=%#x Write=(%#x,%d,%v), want %#x checksum %#x",
				poly, initial, len(data), direct, public, checksum, d.crc, n, err, want, wantChecksum)
		}
		fmt.Fprintf(&rows, "%d %d", poly, initial)
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|%d %d %d %d %d false\n", direct, public, checksum, d.crc, n)
	}
	for i, polynomial := range []uint64{ISO, ECMA, ECMA ^ 1, 0} {
		for _, length := range []int{0, 1, 7, 8, 9, 15, 16, 63, 64, 65, 2047, 2048, 2049, 2056, 2064, 4096, 4097, 4104} {
			data := make([]byte, length)
			for j := range data {
				data[j] = byte(j*17 + i)
			}
			observe(polynomial, ^uint64(length), data, length%2 == 0)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			poly := []uint64{ISO, ECMA, random.Uint64()}[j%3]
			data := make([]byte, j%19)
			for k := range data {
				data[k] = byte(random.Uint32())
			}
			observe(poly, random.Uint64(), data, j%2 == 0)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC64_UPDATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
