package main

import (
	"bytes"
	"encoding"
	"encoding/binary"
	"fmt"
	"hash"
	"hash/fnv"
	"log"
	"math"
	"math/big"
	"math/rand/v2"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	variants := []struct {
		makeHash func() hash.Hash
		width    int
		prime    string
	}{
		{func() hash.Hash { return fnv.New64() }, 64, "100000001b3"},
		{func() hash.Hash { return fnv.New64a() }, 64, "100000001b3"},
		{fnv.New128, 128, "1000000000000000000013b"},
		{fnv.New128a, 128, "1000000000000000000013b"},
	}
	var input bytes.Buffer
	var expected []string
	for i, variant := range variants {
		prime, ok := new(big.Int).SetString(variant.prime, 16)
		if !ok {
			log.Fatal("invalid reference prime")
		}
		modulus := new(big.Int).Lsh(big.NewInt(1), uint(variant.width))
		h, single := variant.makeHash(), variant.makeHash()
		observe := func(high, low uint64, data []byte, split int) {
			var state [16]byte
			binary.BigEndian.PutUint64(state[:8], high)
			binary.BigEndian.PutUint64(state[8:], low)
			digest := state[16-variant.width/8:]
			fixture := append([]byte{'f', 'n', 'v', byte(i + 3)}, digest...)
			for _, target := range []hash.Hash{h, single} {
				if err := target.(encoding.BinaryUnmarshaler).UnmarshalBinary(fixture); err != nil {
					log.Fatal(err)
				}
			}
			fmt.Fprintf(&input, "%d %d %d %d", i, high, low, split)
			for _, b := range data {
				fmt.Fprintf(&input, " %d", b)
			}
			input.WriteByte('\n')
			word := new(big.Int).SetBytes(digest)
			var referenceByte big.Int
			snapshot := func(target hash.Hash, chunk []byte, want *big.Int) string {
				n, err := target.Write(chunk)
				got := new(big.Int).SetBytes(target.Sum(nil))
				if n != len(chunk) || err != nil || got.Cmp(want) != 0 {
					log.Fatalf("variant %d state %x data %x split %d: Write(%x)=(%d, %v, %x), want (%d, nil, %x)",
						i, digest, data, split, chunk, n, err, got, len(chunk), want)
				}
				return fmt.Sprintf("%s %d true", want, n)
			}
			var rows [3]string
			for j, chunk := range [][]byte{data[:split], data[split:]} {
				for _, b := range chunk {
					referenceByte.SetUint64(uint64(b))
					if i%2 == 0 {
						word.Mul(word, prime).Mod(word, modulus).Xor(word, &referenceByte)
					} else {
						word.Xor(word, &referenceByte).Mul(word, prime).Mod(word, modulus)
					}
				}
				rows[j] = snapshot(h, chunk, word)
			}
			rows[2] = snapshot(single, data, word)
			expected = append(expected, rows[0]+" "+rows[1]+" "+rows[2])
		}
		for _, word := range []uint64{0, 1, 1 << 32, 1 << 63, math.MaxUint64} {
			observe(word, word, nil, 0)
			for b := range 256 {
				observe(word^0x80, word, []byte{byte(b)}, b%2)
			}
		}
		for _, seed := range []uint64{17, 103, 2027} {
			random := rand.New(rand.NewPCG(seed, seed+1))
			for j := range 16667 {
				data := make([]byte, j%17)
				for k := range data {
					data[k] = byte(random.Uint32())
				}
				observe(random.Uint64(), random.Uint64(), data, random.IntN(len(data)+1))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-fnv-wide-write", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Matched %d FNV wide Write cases\n", len(expected))
}
