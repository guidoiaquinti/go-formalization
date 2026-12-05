package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"path"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input strings.Builder
	var expected []string
	add := func(raw string) {
		want := strings.HasPrefix(raw, "/")
		if got := path.IsAbs(raw); got != want {
			log.Fatalf("path.IsAbs(%q) = %t, want %t", raw, got, want)
		}
		input.WriteByte('0')
		for i := range len(raw) {
			fmt.Fprintf(&input, " %d", raw[i])
		}
		input.WriteByte('\n')
		if want {
			expected = append(expected, "1")
		} else {
			expected = append(expected, "0")
		}
	}
	add("")
	for first := range 256 {
		add(string([]byte{byte(first)}))
		for second := range 256 {
			add(string([]byte{byte(first), byte(second)}))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 17_000 {
			raw := make([]byte, 3+random.IntN(126))
			for j := range raw {
				raw[j] = byte(random.Uint32())
			}
			if i%2 == 0 {
				raw[0] = '/'
			}
			add(string(raw))
		}
	}
	for i, got := range check.LeanRows("godiff-path-is-abs", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean = %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("path.IsAbs: %d raw-byte profiles agreed\n", len(expected))
}
