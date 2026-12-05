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
	keys := []any{nil, 0, "0", "key", struct{ x int }{1}}
	profiles := 1 << len(keys)
	for subset := range profiles {
		var m sync.Map
		wire.WriteByte('0')
		for i, key := range keys {
			if subset&(1<<i) != 0 {
				m.Store(key, i)
				fmt.Fprint(&wire, " ", i)
			}
		}
		wire.WriteByte('\n')
		for range 2 {
			m.Clear()
			m.Range(func(key, value any) bool {
				log.Fatalf("subset %05b: Range found %v=%v after Clear", subset, key, value)
				return false
			})
			for _, key := range keys {
				if value, ok := m.Load(key); ok || value != nil {
					log.Fatalf("subset %05b: Load(%v) = (%v, %t) after Clear", subset, key, value, ok)
				}
			}
		}
		for i, key := range keys {
			m.Store(key, -i)
			if got, ok := m.Load(key); !ok || got != -i {
				log.Fatalf("subset %05b: map reuse failed for key %v", subset, key)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-sync-map-clear", profiles, &wire) {
		if got != "0" {
			log.Fatalf("subset %05b: Lean returned %q entries", i, got)
		}
	}
	fmt.Printf("%d Go and Lean Map.Clear profiles matched\n", profiles)
}
