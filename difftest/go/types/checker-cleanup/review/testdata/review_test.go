package types

import (
	"slices"
	"testing"
)

type independentCleanupFunc func()

func (f independentCleanupFunc) cleanup() { f() }

func TestGoLeanReviewCheckerCleanup(t *testing.T) {
	check := NewChecker(nil, nil, NewPackage("example.test/cleanup", "p"), nil)
	originalPackage := check.pkg
	var calls []int
	end := func(id int) cleaner {
		return independentCleanupFunc(func() { calls = append(calls, id) })
	}
	last := end(5)
	child := independentCleanupFunc(func() {
		calls = append(calls, 2)
		check.cleaners = append(check.cleaners, last)
	})
	check.cleaners = []cleaner{
		independentCleanupFunc(func() {
			calls = append(calls, 0)
			check.cleaners = append(check.cleaners, child, end(3))
		}),
		independentCleanupFunc(func() {
			calls = append(calls, 1)
			check.cleaners = append(check.cleaners, end(4))
		}),
	}
	want := []int{0, 1, 2, 3, 4, 5}
	for range 2 {
		check.cleanup()
		if !slices.Equal(calls, want) || check.cleaners != nil || check.pkg != originalPackage {
			t.Fatalf("cleanup calls %v, nil queue %t or package changed", calls, check.cleaners == nil)
		}
	}
	check.cleaners = make([]cleaner, 0, 2)
	check.cleanup()
	if check.cleaners != nil || !slices.Equal(calls, want) {
		t.Fatalf("explicit empty queue cleanup: queue %v and calls %v", check.cleaners, calls)
	}
}
