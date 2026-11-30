package main

import (
	"bytes"
	"crypto"
	"fmt"
	"log"
	"math/rand"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func sizeOf(hash crypto.Hash) (result string) {
	defer func() {
		if problem := recover(); problem != nil {
			if problem != "crypto: Size of unknown hash function" {
				panic(problem)
			}
			result = "panic"
		}
	}()
	return strconv.Itoa(hash.Size())
}

func main() {
	sizes := map[crypto.Hash]int{
		crypto.MD4: 16, crypto.MD5: 16, crypto.SHA1: 20, crypto.SHA224: 28,
		crypto.SHA256: 32, crypto.SHA384: 48, crypto.SHA512: 64,
		crypto.MD5SHA1: 36, crypto.RIPEMD160: 20,
		crypto.SHA3_224: 28, crypto.SHA3_256: 32, crypto.SHA3_384: 48, crypto.SHA3_512: 64,
		crypto.SHA512_224: 28, crypto.SHA512_256: 32,
		crypto.BLAKE2s_256: 32, crypto.BLAKE2b_256: 32, crypto.BLAKE2b_384: 48,
		crypto.BLAKE2b_512: 64, crypto.MLDSAMu: 64,
	}
	var hashes []crypto.Hash
	for value := range 24 {
		hashes = append(hashes, crypto.Hash(value))
	}
	high := crypto.Hash(1) << (strconv.IntSize - 1)
	hashes = append(hashes, high-1, high, high+1, ^crypto.Hash(0))
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			hashes = append(hashes, crypto.Hash(random.Uint64()))
		}
	}
	var input bytes.Buffer
	for _, hash := range hashes {
		fmt.Fprintln(&input, strconv.IntSize, uint(hash))
	}
	for i, lean := range check.LeanRows("godiff-crypto-hash-metadata", len(hashes), &input) {
		hash := hashes[i]
		size := "panic"
		if knownSize, ok := sizes[hash]; ok {
			size = strconv.Itoa(knownSize)
		}
		want := fmt.Sprintf("%d %s", uint(hash), size)
		var options crypto.SignerOpts = hash
		actual := fmt.Sprintf("%d %s", uint(options.HashFunc()), sizeOf(hash))
		if actual != want || lean != want {
			log.Fatalf("hash %d: Go %q, Lean %q, want %q", uint(hash), actual, lean, want)
		}
	}
	fmt.Printf("%d %d-bit hash IDs agree, including all known tags and seeds 17, 2718, 65537\n", len(hashes), strconv.IntSize)
}
