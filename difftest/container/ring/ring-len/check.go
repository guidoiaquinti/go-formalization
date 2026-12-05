package main

import (
	"container/ring"
	"fmt"
	"log"
	"math/rand/v2"
	"reflect"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type links struct{ next, prev uintptr }

// Inspect without calling Next or Prev. Either call would initialize the ring
// and could conceal a missed write by Len.
func rawLinks(r *ring.Ring) links {
	value := reflect.ValueOf(r).Elem()
	return links{value.FieldByName("next").Pointer(), value.FieldByName("prev").Pointer()}
}

func main() {
	var input strings.Builder
	var expected []string
	add := func(mode, tail, length, linked int) {
		fmt.Fprintln(&input, mode, tail)
		expected = append(expected, fmt.Sprintf("%d %d", length, linked))
	}
	var empty *ring.Ring
	if got := empty.Len(); got != 0 {
		log.Fatalf("nil receiver: Len = %d, want 0", got)
	}
	add(0, 0, 0, 0)

	zero := &ring.Ring{}
	if got := zero.Len(); got != 1 {
		log.Fatalf("zero value: Len = %d, want 1", got)
	}
	address := reflect.ValueOf(zero).Pointer()
	if got := rawLinks(zero); got != (links{address, address}) || zero.Value != nil {
		log.Fatalf("zero value after Len: links=%v Value=%v, want both self-links and nil Value", got, zero.Value)
	}
	add(1, 0, 1, 1)

	initialized := func(size, offset int) {
		r := ring.New(size).Move(offset)
		r.Value = offset
		before := rawLinks(r)
		if got := r.Len(); got != size {
			log.Fatalf("size=%d offset=%d: Len = %d", size, offset, got)
		}
		if rawLinks(r) != before || r.Value != offset {
			log.Fatalf("size=%d offset=%d: Len changed receiver links or Value", size, offset)
		}
		add(2, size-1, size, 1)
	}
	for size := 1; size <= 32; size++ {
		for offset := 0; offset < size; offset++ {
			initialized(size, offset)
		}
	}
	for _, size := range []int{63, 64, 65, 127, 128, 129, 255, 256, 257, 1024, 4096} {
		initialized(size, size-1)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			size := 1 + rng.IntN(257)
			initialized(size, rng.IntN(size))
		}
	}
	for i, got := range check.LeanRows("godiff-ring-len", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q, expected=%q", i, got, expected[i])
		}
	}
	fmt.Printf("container/ring.Ring.Len: %s %s/%s and Lean agree with the specification on %d cases.\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, len(expected))
}
