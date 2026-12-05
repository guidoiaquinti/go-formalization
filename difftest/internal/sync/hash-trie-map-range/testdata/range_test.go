package sync_test

import (
	"internal/sync"
	"slices"
	"testing"
)

func captureGoLeanRange(call func()) (raised any) {
	defer func() { raised = recover() }()
	call()
	return nil
}

func TestGoLeanHashTrieRange(t *testing.T) {
	sentinel := new(int)
	for _, populated := range []bool{false, true} {
		for stop := range 5 {
			for _, panicAtStop := range []bool{false, true} {
				for _, direct := range []bool{false, true} {
					var want, got []int
					var wantPanic any
					completed := true
					if populated {
						for _, key := range []int{1, 0, 2, 3} {
							want = append(want, key)
							if key == stop {
								completed = false
								if panicAtStop {
									wantPanic = sentinel
								}
								break
							}
						}
					}
					raised := captureGoLeanRange(func() {
						if result := sync.GoLeanHashTrieRange(populated, direct, func(key, value int) bool {
							if value != key*21 {
								t.Fatalf("key %d received value %d", key, value)
							}
							got = append(got, key)
							if key == stop && panicAtStop {
								panic(sentinel)
							}
							return key != stop
						}); result != (!direct || completed) {
							t.Fatalf("direct=%t: unexpected traversal result %t", direct, result)
						}
					})
					if !slices.Equal(got, want) || raised != wantPanic {
						t.Fatalf("populated=%t stop=%d panic=%t: got (%v, %v), want (%v, %v)",
							populated, stop, panicAtStop, got, raised, want, wantPanic)
					}
				}
			}
		}
	}
}
