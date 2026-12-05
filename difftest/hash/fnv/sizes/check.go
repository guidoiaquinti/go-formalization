package main

import (
	"bytes"
	"fmt"
	"hash"
	"hash/fnv"
	"log"
	"reflect"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var expected []string
	variants := []struct {
		newHash func() hash.Hash
		size    int
	}{
		{func() hash.Hash { return fnv.New32() }, 4},
		{func() hash.Hash { return fnv.New32a() }, 4},
		{func() hash.Hash { return fnv.New64() }, 8},
		{func() hash.Hash { return fnv.New64a() }, 8},
		{fnv.New128, 16},
		{fnv.New128a, 16},
	}
	for i, variant := range variants {
		fresh := variant.newHash()
		written := variant.newHash()
		if n, err := written.Write([]byte{0, 0xff, 0x80}); n != 3 || err != nil {
			log.Fatalf("variant %d setup: Write returned (%d, %v)", i, n, err)
		}
		nilReceiver := reflect.Zero(reflect.TypeOf(fresh)).Interface().(hash.Hash)
		for state, h := range []hash.Hash{nilReceiver, fresh, written} {
			want := fmt.Sprintf("%d 1", variant.size)
			if got := fmt.Sprintf("%d %d", h.Size(), h.BlockSize()); got != want {
				log.Fatalf("variant %d state %d: Go=%q, want %q", i, state, got, want)
			}
			present := 0
			if state != 0 {
				present = 1
			}
			fmt.Fprintf(&input, "%d %d %d\n", i, present, state)
			expected = append(expected, want)
		}
	}
	for i, got := range check.LeanRows("godiff-fnv-sizes", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("FNV Size and BlockSize matched %d receiver profiles\n", len(expected))
}
