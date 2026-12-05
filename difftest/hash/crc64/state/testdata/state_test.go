package crc64

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanCrc64State(t *testing.T) {
	var rows strings.Builder
	var absent *digest
	for _, read := range []func(){func() { absent.Sum64() }, absent.Reset} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("operation on nil digest did not panic")
				}
			}()
			read()
		}()
	}
	if absent.Size() != 8 || absent.BlockSize() != 1 {
		t.Fatal("typed nil receiver returned unexpected sizes")
	}
	fmt.Fprintln(&rows, "0 0 0|panic panic 8 1 0:0")

	tables := []*Table{nil, MakeTable(ISO), MakeTable(ECMA), new(Table)}
	index := 0
	add := func(word uint64) {
		id := index % len(tables)
		index++
		table := tables[id]
		state := New(table).(*digest)
		other := New(table).(*digest)
		if state == other || state.crc != 0 || state.tab != table {
			t.Fatalf("New(table %d) did not create an independent zero accumulator", id)
		}
		state.crc = word
		if got := state.Sum64(); got != word || state.crc != word || state.tab != table {
			t.Fatalf("Sum64 from %#x returned %#x or changed the digest", word, got)
		}
		if state.Size() != 8 || state.BlockSize() != 1 || state.crc != word || state.tab != table {
			t.Fatalf("sizes incorrect or modified digest %#x", word)
		}
		state.Reset()
		if state.crc != 0 || state.tab != table {
			t.Fatalf("Reset from %#x did not zero only the CRC", word)
		}
		fmt.Fprintf(&rows, "1 %d %d|%d 0:%d 8 1 0:%d\n", word, id, word, id, id)
	}
	for word := range 256 {
		add(uint64(word))
	}
	for _, word := range []uint64{0xffff, 0x10000, 1<<32 - 1, 1 << 32, 1<<63 - 1, 1 << 63, ^uint64(0)} {
		add(word)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			add(random.Uint64())
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC64_STATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
