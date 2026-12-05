package main

import (
	"bytes"
	"fmt"
	"log"
	"sync"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []string
	keys := []any{nil, 0, "0", (*int)(nil), struct{ x int }{1}}
	values := []any{nil, 42, "42", (*string)(nil), []int{9}}
	for subset := range 1 << len(keys) {
		var m sync.Map
		for i, key := range keys {
			if subset&(1<<i) != 0 {
				m.Store(key, values[i])
			}
		}
		for i, key := range keys {
			value, present := m.Load(key)
			wantPresent := subset&(1<<i) != 0
			if present != wantPresent {
				log.Fatalf("subset %05b key %T: found %t, want %t", subset, key, present, wantPresent)
			}
			want := "missing"
			if wantPresent {
				if i == 4 {
					slice, ok := value.([]int)
					if !ok || len(slice) != 1 || &slice[0] != &values[i].([]int)[0] {
						log.Fatal("Load failed to return the stored slice")
					}
				} else if value != values[i] {
					log.Fatalf("key %T: got (%T) %v, want (%T) %v", key, value, value, values[i], values[i])
				}
				want = fmt.Sprintf("present %d", i)
			} else if value != nil {
				log.Fatalf("missing key %T returned %v", key, value)
			}
			expected = append(expected, want)
			fmt.Fprint(&wire, i)
			for j := range keys {
				if subset&(1<<j) != 0 {
					fmt.Fprint(&wire, " ", j)
				}
			}
			wire.WriteByte('\n')
		}
	}
	for i, got := range check.LeanRows("godiff-sync-map-load", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean Map.Load profiles matched\n", len(expected))
}
