package main

import (
	"fmt"
	"iter"
	"log"
	"maps"
	"slices"
)

type table map[int]int

func validate(all iter.Seq2[int, int], keys, values iter.Seq[int], expected table) {
	var wantKeys, wantValues []int
	for k, v := range expected {
		wantKeys = append(wantKeys, k)
		wantValues = append(wantValues, v)
	}
	slices.Sort(wantKeys)
	slices.Sort(wantValues)
	seen := make(table)
	all(func(k, v int) bool {
		want, exists := expected[k]
		_, repeated := seen[k]
		if !exists || repeated || v != want {
			log.Fatalf("All yielded (%d, %d), expected map %v, previous yields %v", k, v, expected, seen)
		}
		seen[k] = v
		return true
	})
	if len(seen) != len(expected) {
		log.Fatalf("All yielded %v, want %v", seen, expected)
	}
	if got := slices.Sorted(keys); !slices.Equal(got, wantKeys) {
		log.Fatalf("Keys yielded %v, want %v", got, wantKeys)
	}
	if got := slices.Sorted(values); !slices.Equal(got, wantValues) {
		log.Fatalf("Values yielded %v, want %v", got, wantValues)
	}
}

func validateStop(all iter.Seq2[int, int], keys, values iter.Seq[int], expected table) {
	for _, limit := range []int{1, 2} {
		calls := 0
		seen := make(table)
		all(func(k, v int) bool {
			want, exists := expected[k]
			_, repeated := seen[k]
			if !exists || repeated || v != want {
				log.Fatalf("stopped All yielded (%d, %d), expected map %v, previous yields %v", k, v, expected, seen)
			}
			seen[k] = v
			calls++
			return calls < limit
		})
		if calls != limit {
			log.Fatalf("All yielded %d times, want %d", calls, limit)
		}

		calls = 0
		clear(seen)
		keys(func(k int) bool {
			want, exists := expected[k]
			_, repeated := seen[k]
			if !exists || repeated {
				log.Fatalf("stopped Keys yielded %d, expected map %v, previous yields %v", k, expected, seen)
			}
			seen[k] = want
			calls++
			return calls < limit
		})
		if calls != limit {
			log.Fatalf("Keys yielded %d times, want %d", calls, limit)
		}

		calls = 0
		counts := make(map[int]int)
		for _, value := range expected {
			counts[value]++
		}
		values(func(v int) bool {
			if counts[v] == 0 {
				log.Fatalf("stopped Values yielded an unexpected occurrence of %d", v)
			}
			counts[v]--
			calls++
			return calls < limit
		})
		if calls != limit {
			log.Fatalf("Values yielded %d times, want %d", calls, limit)
		}
	}
}

func main() {
	current := table{1: 11, 2: 22, 3: 33}
	all, keys, values := maps.All(current), maps.Keys(current), maps.Values(current)
	captured := current
	current = table{99: 99}
	delete(captured, 2)
	captured[1], captured[4] = -7, -7
	validate(all, keys, values, table{1: -7, 3: 33, 4: -7})

	delete(captured, 3)
	captured[5] = -7
	validateStop(all, keys, values, table{1: -7, 4: -7, 5: -7})
	validate(all, keys, values, table{1: -7, 4: -7, 5: -7})

	clear(captured)
	validate(all, keys, values, nil)
	fmt.Println("Map iteration controls passed for live capture, repeated traversal, early stop, and value multiplicity")
}
