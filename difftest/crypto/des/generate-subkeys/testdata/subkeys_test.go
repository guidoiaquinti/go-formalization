package des

import (
	"encoding/binary"
	"encoding/gob"
	"os"
	"strconv"
	"strings"
	"testing"
)

func selectSubkeyBits(word uint64, table []byte) uint64 {
	var result uint64
	for _, position := range table {
		result = result<<1 | (word>>position)&1
	}
	return result
}

func expectedSubkeys(key []byte) [16]uint64 {
	const mask = 1<<28 - 1
	selected := selectSubkeyBits(binary.BigEndian.Uint64(key), permutedChoice1[:])
	left, right := selected>>28, selected&mask
	offsets := [...]uint{1, 2, 4, 6, 8, 10, 12, 14, 15, 17, 19, 21, 23, 25, 27, 28}
	var result [16]uint64
	for round, offset := range offsets {
		l := (left<<offset)&mask | left>>(28-offset)
		r := (right<<offset)&mask | right>>(28-offset)
		packed := selectSubkeyBits(l<<28|r, permutedChoice2[:])
		for group, lane := range []int{4, 0, 5, 1, 6, 2, 7, 3} {
			result[round] |= ((packed >> (6 * group)) & 255) << (8 * lane)
		}
	}
	return result
}

func invokeSubkeys(c *desCipher, key []byte) (raised any) {
	defer func() { raised = recover() }()
	c.generateSubkeys(key)
	return nil
}

func TestGoLeanDESGenerateSubkeys(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DES_GENERATE_SUBKEYS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key   []byte
		Model string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51076 {
		t.Fatalf("got %d profiles, want 51076", len(rows))
	}
	var cipher desCipher
	for i, row := range rows {
		before := cipher
		raised := invokeSubkeys(&cipher, row.Key)
		if len(row.Key) < 8 {
			if raised == nil || cipher != before || row.Model != "panic" {
				t.Fatalf("row %d: inconsistent short-key panic or receiver change", i)
			}
			continue
		}
		if raised != nil {
			t.Fatalf("row %d: unexpected panic: %v", i, raised)
		}
		want := expectedSubkeys(row.Key)
		if cipher.subkeys != want {
			t.Fatalf("row %d: Go subkeys differ from the table specification", i)
		}
		if i == 0 && want[0] != 0xb0efc772060bffc1 {
			t.Fatal("reference first round differs")
		}
		var fields []string
		for _, word := range want {
			fields = append(fields, strconv.FormatUint(word, 10))
		}
		if row.Model != strings.Join(fields, " ") {
			t.Fatalf("row %d, key %x: Lean subkeys differ from the table specification", i, row.Key)
		}
	}
}
