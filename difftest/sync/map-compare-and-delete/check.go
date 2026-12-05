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
	values := []any{nil, 2, 3, 4, 5}
	for subset := range 1 << len(keys) {
		for target, key := range keys {
			candidates := []any{nil, target + 1, strconv.Itoa(target + 1)}
			codes := []int{0, target + 1, -1}
			for c, old := range candidates {
				var m, swapped sync.Map
				fmt.Fprint(&wire, target, " ", codes[c])
				for i, existing := range keys {
					if subset&(1<<i) != 0 {
						m.Store(existing, values[i])
						swapped.Store(existing, values[i])
						fmt.Fprint(&wire, " ", i)
					}
				}
				wire.WriteByte('\n')
				deleted := subset&(1<<target) != 0 && values[target] == old
				if got := m.CompareAndDelete(key, old); got != deleted {
					log.Fatalf("subset %05b key %T old %v: got %t, want %t", subset, key, old, got, deleted)
				}
				const replacement = "replacement"
				if got := swapped.CompareAndSwap(key, old, replacement); got != deleted {
					log.Fatalf("subset %05b key %T old %v: CompareAndSwap = %t, want %t",
						subset, key, old, got, deleted)
				}
				row := []string{strconv.FormatBool(deleted)}
				swapRow := []string{strconv.FormatBool(deleted)}
				for i, probe := range keys {
					present := subset&(1<<i) != 0 && !(deleted && i == target)
					var want any
					label := "-"
					if present {
						want = values[i]
						label = "0"
						if i != 0 {
							label = strconv.Itoa(i + 1)
						}
					}
					if got, ok := m.Load(probe); got != want || ok != present {
						log.Fatalf("subset %05b target %d probe %d: got (%v, %t), want (%v, %t)",
							subset, target, i, got, ok, want, present)
					}
					row = append(row, label)
					if deleted && i == target {
						want, present, label = replacement, true, "-2"
					}
					if got, ok := swapped.Load(probe); got != want || ok != present {
						log.Fatalf("subset %05b target %d probe %d: after CompareAndSwap got (%v, %t), want (%v, %t)",
							subset, target, i, got, ok, want, present)
					}
					swapRow = append(swapRow, label)
				}
				expected = append(expected, strings.Join(row, " ")+" | "+strings.Join(swapRow, " "))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-sync-map-compare-and-delete", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean profiles matched per compare-and-update operation\n", len(expected))
}
