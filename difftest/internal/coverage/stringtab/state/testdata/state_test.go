package stringtab

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanStringTableState(t *testing.T) {
	var rows strings.Builder
	bit := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	observe := func(frozen, duplicate bool, length int, filler byte, suffix []byte) {
		var table Writer
		table.InitWriter()
		if table.stab == nil || len(table.stab) != 0 || !bytes.Equal(table.tmp, make([]byte, 64)) {
			t.Fatal("InitWriter did not initialize the map and scratch")
		}
		entry := string(append(bytes.Repeat([]byte{filler}, length), suffix...))
		first := table.Lookup(entry)
		if first != 0 {
			t.Fatalf("first index=%d", first)
		}
		if frozen {
			table.Freeze()
		}
		second := entry
		if !duplicate {
			second += "\x00"
		}
		next := func() (value string) {
			defer func() {
				if failure := recover(); failure != nil {
					if !frozen || duplicate || failure != "internal error: string table previously frozen" {
						panic(failure)
					}
					value = "panic"
				}
			}()
			return fmt.Sprint(table.Lookup(second))
		}()
		want := []string{entry}
		if !duplicate && !frozen {
			want = append(want, second)
		}
		var encoded []byte
		encoded = binary.AppendUvarint(encoded, uint64(len(want)))
		for i, s := range want {
			if table.strs[i] != s || table.stab[s] != uint32(i) {
				t.Fatalf("entry %d mismatch", i)
			}
			encoded = binary.AppendUvarint(encoded, uint64(len(s)))
			encoded = append(encoded, s...)
		}
		size := table.Size()
		if table.Nentries() != uint32(len(want)) || table.frozen != frozen || size != uint32(len(encoded)) {
			t.Fatalf("unexpected entry count, freeze flag or size: %d %t %d", table.Nentries(), table.frozen, size)
		}
		fmt.Fprintf(&rows, "%d %d %d %d", bit(frozen), bit(duplicate), length, filler)
		for _, b := range suffix {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|64 %d %s %d %t %d:", first, next, table.Nentries(), table.frozen, size)
		for i, b := range table.tmp {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, b)
		}
		rows.WriteByte('\n')
	}
	for _, length := range []int{0, 1, 2, 126, 127, 128, 16383, 16384} {
		for _, frozen := range []bool{false, true} {
			for _, duplicate := range []bool{false, true} {
				observe(frozen, duplicate, length, 0xff, nil)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			suffix := make([]byte, j%7)
			for i := range suffix {
				suffix[i] = byte(random.Uint32())
			}
			observe(j%2 == 0, j%3 == 0, j%21, byte(random.Uint32()), suffix)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_STRINGTAB_STATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
