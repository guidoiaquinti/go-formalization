package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []string
	keys := []any{nil, 0, "0", (*int)(nil), struct{ x int }{1}}
	for subset := range 1 << len(keys) {
		for target, key := range keys {
			for code, value := range []any{nil, -1} {
				var stored, swapped, loadedOrStored, loadedAndDeleted, deleted sync.Map
				fmt.Fprint(&wire, target, " ", -code)
				for i, existing := range keys {
					if subset&(1<<i) != 0 {
						var old any = i + 1
						if i == 0 {
							old = nil
						}
						stored.Store(existing, old)
						swapped.Store(existing, old)
						loadedOrStored.Store(existing, old)
						loadedAndDeleted.Store(existing, old)
						deleted.Store(existing, old)
						fmt.Fprint(&wire, " ", i)
					}
				}
				wire.WriteByte('\n')
				stored.Store(key, value)
				previous, loaded := swapped.Swap(key, value)
				wantLoaded := subset&(1<<target) != 0
				var previousValue any
				previousLabel := "-"
				if wantLoaded {
					if target == 0 {
						previousLabel = "0"
					} else {
						previousValue, previousLabel = target+1, strconv.Itoa(target+1)
					}
				}
				if previous != previousValue || loaded != wantLoaded {
					log.Fatalf("subset %05b target %d: Swap = (%v, %t), want (%v, %t)",
						subset, target, previous, loaded, previousValue, wantLoaded)
				}
				actualValue, actualLabel := value, strconv.Itoa(-code)
				if wantLoaded {
					actualValue, actualLabel = previousValue, previousLabel
				}
				if got, ok := loadedOrStored.LoadOrStore(key, value); got != actualValue || ok != wantLoaded {
					log.Fatalf("subset %05b target %d: LoadOrStore = (%v, %t), want (%v, %t)",
						subset, target, got, ok, actualValue, wantLoaded)
				}
				if got, ok := loadedAndDeleted.LoadAndDelete(key); got != previousValue || ok != wantLoaded {
					log.Fatalf("subset %05b target %d: LoadAndDelete = (%v, %t), want (%v, %t)",
						subset, target, got, ok, previousValue, wantLoaded)
				}
				deleted.Delete(key)
				var row, retained, remaining []string
				for i, probe := range keys {
					want, present := any(nil), false
					label := "-"
					switch {
					case i == target:
						want, present, label = value, true, strconv.Itoa(-code)
					case subset&(1<<i) != 0:
						want, present, label = i+1, true, strconv.Itoa(i+1)
						if i == 0 {
							want, label = nil, "0"
						}
					}
					for _, m := range []*sync.Map{&stored, &swapped} {
						if got, ok := m.Load(probe); got != want || ok != present {
							log.Fatalf("subset %05b target %d probe %d: got (%v, %t), want (%v, %t)",
								subset, target, i, got, ok, want, present)
						}
					}
					row = append(row, label)
					if i == target {
						want, label = actualValue, actualLabel
					}
					if got, ok := loadedOrStored.Load(probe); got != want || ok != present {
						log.Fatalf("subset %05b target %d probe %d: after LoadOrStore got (%v, %t), want (%v, %t)",
							subset, target, i, got, ok, want, present)
					}
					retained = append(retained, label)
					if i == target {
						want, present, label = nil, false, "-"
					}
					for _, m := range []*sync.Map{&loadedAndDeleted, &deleted} {
						if got, ok := m.Load(probe); got != want || ok != present {
							log.Fatalf("subset %05b target %d probe %d: after deletion got (%v, %t), want (%v, %t)",
								subset, target, i, got, ok, want, present)
						}
					}
					remaining = append(remaining, label)
				}
				state := strings.Join(row, " ")
				expected = append(expected, fmt.Sprintf("%s | %s %s | %s %t %s", state, previousLabel, state, actualLabel, wantLoaded, strings.Join(retained, " "))+" | "+previousLabel+" "+strings.Join(remaining, " ")+" | "+strings.Join(remaining, " "))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-sync-map-store", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean profiles matched per map operation\n", len(expected))
}
