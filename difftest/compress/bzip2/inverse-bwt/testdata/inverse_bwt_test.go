package bzip2

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanInverseBWT(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BZIP2_INVERSE_BWT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data   []byte
		Origin int
		Want   string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		var counts [256]uint
		table := make([]uint32, len(tc.Data))
		for j, b := range tc.Data {
			table[j] = uint32(b)
			counts[b]++
		}
		first := inverseBWT(table, uint(tc.Origin), counts[:])
		words := make([]string, len(table))
		for j, word := range table {
			words[j] = strconv.FormatUint(uint64(word), 10)
		}
		var changes []string
		var previous uint
		for j, running := range counts {
			if running != previous {
				changes = append(changes, fmt.Sprintf("%d:%d", j, running))
			}
			previous = running
		}
		got := fmt.Sprintf("%d|%s|%s", first, strings.Join(words, ","), strings.Join(changes, ","))
		if got != tc.Want {
			t.Fatalf("case %d: got %q, want %q", i, got, tc.Want)
		}
	}
}
