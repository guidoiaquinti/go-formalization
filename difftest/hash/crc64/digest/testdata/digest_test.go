package crc64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanCrc64Digest(t *testing.T) {
	var rows strings.Builder
	var absent *digest
	for _, read := range []func(){func() { absent.Sum(nil) }, func() { absent.Clone() }} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("operation on nil digest did not panic")
				}
			}()
			read()
		}()
	}
	fmt.Fprintln(&rows, "0 0 0|panic panic")
	tables := []*Table{nil, MakeTable(ISO), MakeTable(ECMA), new(Table)}
	index := 0
	observe := func(word uint64) {
		id := index % len(tables)
		length := index % 11
		extra := (index % 2) * 8
		index++
		table := tables[id]
		state := digest{word, table}
		prefix := make([]byte, length, length+extra)
		for j := range prefix {
			prefix[j] = byte(word >> (j % 8 * 8))
		}
		want := binary.BigEndian.AppendUint64(bytes.Clone(prefix), word)
		got := state.Sum(prefix)
		if !bytes.Equal(got, want) || !bytes.Equal(prefix, want[:length]) || state.crc != word || state.tab != table {
			t.Fatalf("Sum from %#x prefix %x: got %x want %x, or digest changed", word, prefix, got, want)
		}
		cloned, err := state.Clone()
		copyState, ok := cloned.(*digest)
		if err != nil || !ok || copyState == &state || copyState.crc != word || copyState.tab != table {
			t.Fatalf("Clone from %#x did not copy state with the same table: %v", word, err)
		}
		state.crc ^= 1
		if copyState.crc != word {
			t.Fatal("original mutation changed the copy")
		}
		copyState.crc ^= 2
		if state.crc != word^1 {
			t.Fatal("copy mutation changed the original")
		}
		fmt.Fprintf(&rows, "1 %d %d", word, id)
		for _, b := range prefix {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|%d:%d:false", word, id)
		for _, b := range got {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('\n')
	}
	for word := range 256 {
		observe(uint64(word))
	}
	for _, word := range []uint64{0xffff, 0x10000, 1<<32 - 1, 1 << 32, 1<<63 - 1, 1 << 63, ^uint64(0)} {
		observe(word)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			observe(random.Uint64())
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC64_DIGEST_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
