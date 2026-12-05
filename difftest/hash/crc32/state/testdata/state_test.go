package crc32

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func reviewCRCBytes(raw []byte) string {
	formatted := make([]string, len(raw))
	for i, b := range raw {
		formatted[i] = strconv.Itoa(int(b))
	}
	return strings.Join(formatted, ",")
}

func TestGoLeanCRC32State(t *testing.T) {
	var rows strings.Builder
	var absent *digest
	guard := []byte{71, 72, 73, 74, 75}
	for _, call := range []func(){absent.Reset, func() { absent.Sum32() }, func() { absent.Sum(guard[:1]) }} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("operation on nil digest did not panic")
				}
			}()
			call()
		}()
	}
	if absent.Size() != 4 || absent.BlockSize() != 1 || !bytes.Equal(guard, []byte{71, 72, 73, 74, 75}) {
		t.Fatal("nil size methods returned wrong values or Sum modified the backing")
	}
	fmt.Fprintln(&rows, "0 0 0 1 71 72 73 74 75|4 1|panic|panic|panic|71,72,73,74,75|false")
	table := new(Table)
	add := func(word uint32, tablePresent, length, spare int) {
		t.Helper()
		var tab *Table
		if tablePresent == 1 {
			tab = table
		}
		state := digest{crc: word, tab: tab}
		backing := make([]byte, length+spare)
		for i := range backing {
			backing[i] = byte(0xa0 + i)
		}
		old := bytes.Clone(backing)
		encoded := binary.BigEndian.AppendUint32(bytes.Clone(old[:length]), word)
		wantReuse := spare >= 4
		result := state.Sum(backing[:length])
		reuse := len(backing) != 0 && &result[0] == &backing[0]
		if wantReuse {
			copy(old[:length+4], encoded)
		}
		if !bytes.Equal(result, encoded) || !bytes.Equal(backing, old) || reuse != wantReuse {
			t.Fatalf("Sum word=%#x len=%d spare=%d: bytes, old backing or reuse mismatch", word, length, spare)
		}
		if state.Size() != 4 || state.BlockSize() != 1 || state.Sum32() != word ||
			state.crc != word || state.tab != tab {
			t.Fatalf("word=%#x: size, raw checksum or receiver preservation mismatch", word)
		}
		state.Reset()
		if state.crc != 0 || state.tab != tab {
			t.Fatalf("Reset from %#x altered the table or failed to clear the word", word)
		}
		fmt.Fprintf(&rows, "1 %d %d %d", word, tablePresent, length)
		for i := range backing {
			fmt.Fprintf(&rows, " %d", byte(0xa0+i))
		}
		fmt.Fprintf(&rows, "|4 1|%d|0 %d|%s|%s|%t\n",
			word, tablePresent, reviewCRCBytes(encoded), reviewCRCBytes(old), reuse)
	}
	for word := range 256 {
		add(uint32(word), word%2, 1, word%6)
	}
	for i, word := range []uint32{0x0000ffff, 0x00010000, 0x7fffffff, 0x80000000, 0xffff0000, 0xfffffffe, 0xffffffff} {
		add(word, i%2, i, i)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			add(random.Uint32(), random.IntN(2), random.IntN(9), random.IntN(9))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC32_STATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
