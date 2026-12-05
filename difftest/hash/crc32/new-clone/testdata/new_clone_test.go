package crc32

import (
	"fmt"
	"hash"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanCRC32NewClone(t *testing.T) {
	if updateIEEE != nil {
		t.Fatal("expected an uninitialized IEEE implementation in the fresh test process")
	}

	var rows strings.Builder
	equalCopy := *IEEETable
	tables := []*Table{nil, IEEETable, &equalCopy, new(Table)}
	ready := false
	construct := func(id int, ieee bool) {
		t.Helper()
		table := tables[id]
		constructor := func() hash.Hash32 { return New(table) }
		if ieee {
			constructor = NewIEEE
			fmt.Fprintf(&rows, "1 %d|", boolAsDigit(ready))
		} else {
			fmt.Fprintf(&rows, "0 %d %d|", id, boolAsDigit(ready))
		}
		wantReady := ready || id == 1
		first, second := constructor().(*digest), constructor().(*digest)
		if first == second || first.crc != 0 || second.crc != 0 ||
			first.tab != table || second.tab != table || (updateIEEE != nil) != wantReady {
			t.Fatalf("constructor table=%d IEEE=%t ready=%t returned wrong state or identity", id, ieee, ready)
		}
		first.crc = 17
		first.tab = tables[3]
		if second.crc != 0 || second.tab != table {
			t.Fatal("constructor results shared receiver state")
		}
		fmt.Fprintf(&rows, "0 %d %t\n", id, wantReady)
		ready = wantReady
	}
	// The cold constructor sees each non-IEEE pointer before initialization.
	for _, id := range []int{0, 2, 3} {
		construct(id, false)
	}
	construct(1, false)
	for id := range tables {
		construct(id, false)
	}
	construct(1, true)

	var absent *digest
	func() {
		defer func() {
			if recover() == nil {
				t.Error("Clone on a typed nil receiver did not panic")
			}
		}()
		absent.Clone()
	}()
	fmt.Fprintln(&rows, "2 0 0 0|panic")
	observe := func(id int, word uint32) {
		t.Helper()
		table := tables[id]
		original := &digest{crc: word, tab: table}
		beforeReady := updateIEEE != nil
		carrier, err := original.Clone()
		copied, ok := carrier.(*digest)
		if err != nil || !ok || copied == nil || copied == original ||
			copied.crc != word || copied.tab != table ||
			original.crc != word || original.tab != table || (updateIEEE != nil) != beforeReady {
			t.Fatalf("Clone table=%d word=%#x: wrong result, receiver, or shared state", id, word)
		}
		copied.crc = ^word
		copied.tab = tables[(id+1)%len(tables)]
		if original.crc != word || original.tab != table {
			t.Fatal("mutating Clone result changed its receiver")
		}
		fmt.Fprintf(&rows, "2 1 %d %d|%d %d\n", id, word, word, id)
	}
	for word := range 256 {
		observe(word%len(tables), uint32(word))
	}
	for i, word := range []uint32{0x0000ffff, 0x00010000, 0x7fffffff, 0x80000000, 0xffff0000, 0xfffffffe, 0xffffffff} {
		observe(i%len(tables), word)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			observe(random.IntN(len(tables)), random.Uint32())
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC32_NEW_CLONE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

func boolAsDigit(value bool) int {
	if value {
		return 1
	}
	return 0
}
