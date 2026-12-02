package main

import (
	"bytes"
	"crypto/des"
	"fmt"
	"log"
	"math"
	"math/rand"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	sizes := []int{math.MinInt, math.MinInt + 1, -101, -100, -99, -10, -9, -1,
		0, 1, 7, 8, 9, 10, 23, 24, 25, 99, 100, 101, math.MaxInt - 1, math.MaxInt}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			sizes = append(sizes, int(random.Uint64()))
		}
	}
	var wire bytes.Buffer
	for _, size := range sizes {
		fmt.Fprintf(&wire, "%d %d\n", strconv.IntSize, size)
	}
	for i, model := range check.LeanRows("godiff-des-key-size-error", len(sizes), &wire) {
		size := sizes[i]
		actual := des.KeySizeError(size).Error()
		expected := fmt.Sprintf("crypto/des: invalid key size %d", size)
		if model != expected || actual != expected {
			log.Fatalf("KeySizeError(%d): Go %q, Lean %q, want %q", size, actual, model, expected)
		}
	}
	fmt.Printf("%d Go and Lean DES key size errors matched\n", len(sizes))
}
