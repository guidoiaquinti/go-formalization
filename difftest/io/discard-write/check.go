package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input strings.Builder
	var rows []string
	record := func(payload []byte) {
		before := bytes.Clone(payload)
		// In the pinned package the exported variable holds a discard value.
		if n, err := io.Discard.Write(payload); n != len(payload) || err != nil || !bytes.Equal(payload, before) {
			log.Fatalf("input=%x: Go=(%d, %v), after=%x", before, n, err, payload)
		}
		input.WriteByte('0')
		for _, b := range payload {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		rows = append(rows, fmt.Sprintf("%d true", len(payload)))
	}
	for _, payload := range [][]byte{nil, {}, {0}, {0xff, 0x80}} {
		record(payload)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 16800 {
			payload := make([]byte, random.IntN(96))
			for j := range payload {
				payload[j] = byte(random.Uint32())
			}
			record(payload)
		}
	}
	for i, got := range check.LeanRows("godiff-io-discard-write", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d discard.Write cases matched in Go and Lean\n", len(rows))
}
