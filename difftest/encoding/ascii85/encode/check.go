package main

import (
	"bytes"
	"encoding/ascii85"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand/v2"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func maxLength(n int) int64 {
	modulus := new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)
	half := new(big.Int).Rsh(new(big.Int).Set(modulus), 1)
	wrap := func(word *big.Int) {
		word.Mod(word, modulus)
		if word.Cmp(half) >= 0 {
			word.Sub(word, modulus)
		}
	}
	word := new(big.Int).Add(big.NewInt(int64(n)), big.NewInt(3))
	wrap(word)
	word.Quo(word, big.NewInt(4)).Mul(word, big.NewInt(5))
	wrap(word)
	return word.Int64()
}

func reference(source []byte) []byte {
	var result []byte
	for start := 0; start < len(source); start += 4 {
		block := source[start:min(start+4, len(source))]
		var word uint64
		for i, value := range block {
			word += uint64(value) << (8 * (3 - i))
		}
		if len(block) == 4 && word == 0 {
			result = append(result, 'z')
			continue
		}
		weight := uint64(85 * 85 * 85 * 85)
		for range len(block) + 1 {
			result = append(result, '!'+byte(word/weight))
			word %= weight
			weight /= 85
		}
	}
	return result
}

func main() {
	var input bytes.Buffer
	var expected []string
	observe := func(n int, offset int64, source []byte) {
		if got, want := ascii85.MaxEncodedLen(n), maxLength(n); int64(got) != want {
			log.Fatalf("MaxEncodedLen(%d)=%d, want %d", n, got, want)
		}
		message := ascii85.CorruptInputError(offset).Error()
		if want := fmt.Sprintf("illegal ascii85 data at input byte %d", offset); message != want {
			log.Fatalf("CorruptInputError(%d)=%q, want %q", offset, message, want)
		}
		before := bytes.Clone(source)
		dst := bytes.Repeat([]byte{165}, ascii85.MaxEncodedLen(len(source))+3)
		written := ascii85.Encode(dst, source)
		if want := reference(source); !bytes.Equal(dst[:written], want) || !bytes.Equal(source, before) {
			log.Fatalf("Encode(%x)=%q, want %q, or changed source", before, dst[:written], want)
		}
		fmt.Fprintf(&input, "%d %d %d", strconv.IntSize, n, offset)
		for _, b := range source {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		var row bytes.Buffer
		fmt.Fprintf(&row, "%d %d", ascii85.MaxEncodedLen(n), written)
		for _, b := range dst {
			fmt.Fprintf(&row, " %d", b)
		}
		fmt.Fprintf(&row, " / %s", message)
		expected = append(expected, row.String())
	}
	for i, n := range []int{math.MinInt, math.MinInt + 1, -5, -4, -1, 0, 1, 3, 4, 5, math.MaxInt - 3, math.MaxInt - 2, math.MaxInt} {
		offsets := []int64{math.MinInt64, -1, 0, 1, math.MaxInt64}
		observe(n, offsets[i%len(offsets)], make([]byte, i))
	}
	for b := range 256 {
		observe(b, int64(b), []byte{byte(b), 0, 0, 0, 255})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			source := make([]byte, j%33)
			for i := range source {
				if j%4 != 0 || i >= 4 {
					source[i] = byte(random.Uint32())
				}
			}
			observe(int(random.Uint64()), int64(random.Uint64()), source)
		}
	}
	for i, got := range check.LeanRows("godiff-ascii85-encode", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q Go=%q", i, got, expected[i])
		}
	}
	fmt.Printf("Matched %d ASCII85 encoding profiles per declaration\n", len(expected))
}
