package main

import (
	"fmt"
	"hash/maphash"
	"log"
)

type receiver struct {
	hash     *maphash.Hash
	occupied int
}

func failureCount(profiles []receiver, sizes func(receiver) (int, int)) (int, int) {
	var sizeFailures, blockFailures int
	for _, profile := range profiles {
		size, block := sizes(profile)
		if size != 8 {
			sizeFailures++
		}
		if block != 128 {
			blockFailures++
		}
	}
	return sizeFailures, blockFailures
}

func main() {
	var value maphash.Hash
	if err := value.WriteByte(0xff); err != nil {
		log.Fatal(err)
	}
	profiles := []receiver{{nil, 0}, {new(maphash.Hash), 0}, {&value, 1}}
	actual := func(r receiver) (int, int) { return r.hash.Size(), r.hash.BlockSize() }
	sizeInBits := func(r receiver) (int, int) { return r.hash.Size() * 8, r.hash.BlockSize() }
	usedBytes := func(r receiver) (int, int) { return r.hash.Size(), r.occupied }
	if s, b := failureCount(profiles, actual); s != 0 || b != 0 {
		log.Fatalf("Go failures: Size=%d, BlockSize=%d", s, b)
	}
	if s, b := failureCount(profiles, sizeInBits); s != 3 || b != 0 {
		log.Fatalf("size-in-bits mutant failures: Size=%d, BlockSize=%d", s, b)
	}
	if s, b := failureCount(profiles, usedBytes); s != 0 || b != 3 {
		log.Fatalf("used-bytes mutant failures: Size=%d, BlockSize=%d", s, b)
	}
	fmt.Println("maphash size controls passed three receiver profiles and rejected each mutant three times")
}
