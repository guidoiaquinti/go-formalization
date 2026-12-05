package crc32

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func generatedCRC32TableWord(seed uint64, index int) uint32 {
	word := seed + (uint64(index)+1)*0x9e3779b97f4a7c15
	word = (word ^ (word >> 30)) * 0xbf58476d1ce4e5b9
	word = (word ^ (word >> 27)) * 0x94d049bb133111eb
	return uint32(word ^ (word >> 31))
}

func TestGoLeanCRC32TableSum(t *testing.T) {
	var rows strings.Builder
	check := func(table *Table) {
		t.Helper()
		var saved Table
		if table != nil {
			saved = *table
		}
		want := binaryTableHash(table)
		got := tableSum(table)
		if got != want || table != nil && *table != saved {
			t.Fatalf("tableSum returned %#x, want %#x; input retained=%t", got, want, table == nil || *table == saved)
		}
		fmt.Fprintf(&rows, "|%d\n", got)
	}
	writeTable := func(table *Table) {
		rows.WriteString("2")
		for _, word := range table {
			fmt.Fprintf(&rows, " %d", word)
		}
		check(table)
	}

	rows.WriteString("0")
	check(nil)
	for _, table := range []*Table{IEEETable, MakeTable(Castagnoli), new(Table)} {
		writeTable(table)
	}
	// The first two words identify each accepted generated table.
	seen := make(map[[2]uint32]bool)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 1))
		for range 17_000 {
			id := random.Uint64()
			key := [2]uint32{generatedCRC32TableWord(id, 0), generatedCRC32TableWord(id, 1)}
			for seen[key] {
				id = random.Uint64()
				key = [2]uint32{generatedCRC32TableWord(id, 0), generatedCRC32TableWord(id, 1)}
			}
			seen[key] = true
			var table Table
			for i := range table {
				table[i] = generatedCRC32TableWord(id, i)
			}
			fmt.Fprintf(&rows, "1 %d", id)
			check(&table)
		}
		random = rand.New(rand.NewPCG(seed, 0))
		for range 8 {
			var table Table
			for i := range table {
				table[i] = random.Uint32()
			}
			writeTable(&table)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC32_TABLE_SUM_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
