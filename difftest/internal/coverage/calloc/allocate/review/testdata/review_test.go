package calloc

import "testing"

func TestGoLeanCounterAllocReview(t *testing.T) {
	check := func(call func(*BatchCounterAlloc, int) []uint32) bool {
		pool := []uint32{7, 11, 13}
		allocator := BatchCounterAlloc{pool: pool}
		first := call(&allocator, 1)
		second := call(&allocator, 2)
		if len(first) != 1 || cap(first) != 3 || len(second) != 2 || cap(second) != 2 ||
			&first[0] != &pool[0] || &second[0] != &pool[1] || len(allocator.pool) != 0 {
			return false
		}
		grown := call(&allocator, 1)
		return len(grown) == 1 && cap(grown) == 8192 && grown[0] == 0 &&
			len(allocator.pool) == 8191 && &grown[:2][1] == &allocator.pool[0]
	}
	if !check((*BatchCounterAlloc).AllocateCounters) {
		t.Fatal("allocator lost reuse, capacity, or fresh suffix behavior")
	}
	if check(func(allocator *BatchCounterAlloc, n int) []uint32 {
		counters := allocator.AllocateCounters(n)
		return counters[:n:n]
	}) {
		t.Fatal("control accepted clamping the returned capacity")
	}
}
