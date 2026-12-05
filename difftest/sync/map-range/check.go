package main

import (
	"bytes"
	"fmt"
	"log"
	"math/bits"
	"sync"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func iterate(m *sync.Map, visit func(any, any) bool) (panicValue any) {
	defer func() { panicValue = recover() }()
	m.Range(visit)
	return nil
}

func main() {
	var wire bytes.Buffer
	var expected []string
	keys := []any{nil, 0, "0", (*int)(nil), struct{ x int }{1}}
	keyIndex := make(map[any]int)
	for i, key := range keys {
		keyIndex[key] = i
	}
	sentinel := new(int)
	for subset := range 1 << len(keys) {
		var m sync.Map
		for i, key := range keys {
			if subset&(1<<i) != 0 {
				m.Store(key, i)
			}
		}
		size := bits.OnesCount(uint(subset))
		for stop := 1; stop <= len(keys)+1; stop++ {
			for panicAtStop := range 2 {
				count, seen := 0, 0
				raised := iterate(&m, func(key, value any) bool {
					i, ok := keyIndex[key]
					if !ok || subset&(1<<i) == 0 || seen&(1<<i) != 0 || value != i {
						log.Fatalf("subset %05b: unexpected binding (%v, %v)", subset, key, value)
					}
					seen |= 1 << i
					count++
					if count == stop && panicAtStop == 1 {
						panic(sentinel)
					}
					return count != stop
				})
				wantCount := min(size, stop)
				var wantPanic any
				outcome := "returned"
				if stop <= size && panicAtStop == 1 {
					wantPanic = sentinel
					outcome = "panic"
				}
				if count != wantCount || raised != wantPanic {
					log.Fatalf("subset %05b stop %d: got count %d and panic %v, want %d and %v",
						subset, stop, count, raised, wantCount, wantPanic)
				}
				fmt.Fprintln(&wire, size, stop, panicAtStop)
				expected = append(expected, fmt.Sprintf("%d %s", wantCount, outcome))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-sync-map-range", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean Map.Range profiles matched\n", len(expected))
}
