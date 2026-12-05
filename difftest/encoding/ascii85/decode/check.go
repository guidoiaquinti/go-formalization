package main

import (
	"bytes"
	"encoding/ascii85"
	"fmt"
	"log"
	"math/rand/v2"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var expected []string
	observe := func(source []byte, length int, flush bool) {
		dst := bytes.Repeat([]byte{165}, length)
		written, consumed, err := ascii85.Decode(dst, source, flush)
		failure := "-"
		if err != nil {
			offset, ok := err.(ascii85.CorruptInputError)
			if !ok {
				log.Fatalf("unexpected error %T", err)
			}
			failure = strconv.FormatInt(int64(offset), 10)
		}
		flag := 0
		if flush {
			flag = 1
		}
		fmt.Fprintf(&input, "%d %d", flag, length)
		for _, b := range source {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		var row bytes.Buffer
		fmt.Fprintf(&row, "%d %d %s", written, consumed, failure)
		for _, b := range dst {
			fmt.Fprintf(&row, " %d", b)
		}
		expected = append(expected, row.String())
	}
	dst := bytes.Repeat([]byte{165}, 8)
	n, consumed, err := ascii85.Decode(dst, []byte("z~"), true)
	if n != 0 || consumed != 0 || err != ascii85.CorruptInputError(1) ||
		!bytes.Equal(dst, []byte{0, 0, 0, 0, 165, 165, 165, 165}) {
		log.Fatalf("invalid input after valid block: got (%d,%d,%v), destination %x", n, consumed, err, dst)
	}
	for _, source := range []string{"", "!", "!!", "!!!", "!!!!", "!!!!!", "z", "zz", "z~", "z!", "!z",
		"uuuuu", "\r\n\x00!\x20!!!", "<~z~>", "s8W-!", "s8W-\""} {
		for _, length := range []int{0, 3, 4, 5, 8, 16} {
			observe([]byte(source), length, false)
			observe([]byte(source), length, true)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			source := make([]byte, j%41)
			for i := range source {
				if j%3 == 0 {
					source[i] = byte(random.Uint32())
				} else {
					source[i] = byte(random.IntN(85) + 33)
				}
			}
			if j%5 == 0 {
				encoded := make([]byte, ascii85.MaxEncodedLen(len(source)))
				source = encoded[:ascii85.Encode(encoded, source)]
			}
			observe(source, random.IntN(48), j%2 == 0)
		}
	}
	for i, got := range check.LeanRows("godiff-ascii85-decode", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q Go=%q", i, got, expected[i])
		}
	}
	fmt.Printf("Matched %d ASCII85 decoding profiles\n", len(expected))
}
