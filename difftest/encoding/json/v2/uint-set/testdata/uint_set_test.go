package json

import (
	"bufio"
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanUIntSet(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_UINT_SET"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 63456
	if override := os.Getenv("GOLEAN_JSONV2_UINT_SET_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(bufio.NewReader(f))
	bit := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}
	word := func(w uintSet64) string { return strconv.FormatUint(uint64(w), 10) }
	for n := 0; ; n++ {
		var r struct {
			Word, BitIndex, Low, First, Second uint64
			Initial, Index, Query              int
			Want                               string
		}
		if err := dec.Decode(&r); err == io.EOF && n == count {
			t.Logf("%d pinned uint-set rows", n)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", n, err)
		}
		one := uintSet64(r.Word)
		bitIndex := uint(r.BitIndex)
		if uint64(bitIndex) != r.BitIndex {
			bitIndex = 64
		}
		before := one.has(bitIndex)
		one.set(bitIndex)
		storage := []uintSet64{uintSet64(r.First), uintSet64(r.Second)}
		s := uintSet{lo: uintSet64(r.Low), hi: storage[:r.Initial:r.Initial]}
		i, j := uint(r.Index), uint(r.Query)
		oldI, oldJ := s.has(i), s.has(j)
		fresh, again := s.insert(i), s.insert(i)
		cells := []string{bit(before), word(one), bit(oldI), bit(oldJ), bit(fresh), bit(again), bit(s.has(i)), bit(s.has(j)), word(s.lo)}
		for k := range 10 {
			w := uintSet64(0)
			if k < len(s.hi) {
				w = s.hi[k]
			}
			cells = append(cells, word(w))
		}
		for k := 10; k < len(s.hi); k++ {
			if s.hi[k] != 0 {
				t.Fatalf("row %d: unexpected populated high word at %d", n, k)
			}
		}
		if got := strings.Join(cells, "|"); got != r.Want {
			t.Fatalf("row %d: Go %q, Lean %q", n, got, r.Want)
		}
	}
}
