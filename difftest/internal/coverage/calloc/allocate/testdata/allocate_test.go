package calloc

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanCallocAllocate(t *testing.T) {
	var rows strings.Builder
	backing := make([]uint32, 16384)
	observe := func(capacity, request int) {
		offset := len(backing) - capacity
		pool := backing[offset:]
		if capacity == 0 {
			pool = nil
		}
		allocator := BatchCounterAlloc{pool: pool}
		fmt.Fprintf(&rows, "%d %d|", capacity, request)
		if request < 0 {
			func() {
				defer func() {
					if recover() == nil {
						t.Fatalf("negative request %d did not panic", request)
					}
				}()
				allocator.AllocateCounters(request)
			}()
			if cap(allocator.pool) != capacity || len(allocator.pool) != capacity ||
				(capacity != 0 && &allocator.pool[0] != &pool[0]) {
				t.Fatal("negative request altered the pool")
			}
			fmt.Fprintln(&rows, "panic")
			return
		}
		result := allocator.AllocateCounters(request)
		fresh := cap(result) > 0 && (capacity == 0 || &result[:1][0] != &pool[0])
		wantCapacity := capacity
		if request > capacity {
			wantCapacity = max(8192, request)
		}
		if len(result) != request || cap(result) != wantCapacity || len(allocator.pool) != wantCapacity-request ||
			cap(allocator.pool) != wantCapacity-request || fresh != (request > capacity) {
			t.Fatalf("capacity=%d request=%d: result=%d/%d remaining=%d/%d fresh=%t",
				capacity, request, len(result), cap(result), len(allocator.pool), cap(allocator.pool), fresh)
		}
		if fresh {
			for i, v := range result[:cap(result)] {
				if v != 0 {
					t.Fatalf("fresh pool word %d was %d", i, v)
				}
			}
		}
		if len(allocator.pool) > 0 {
			full := result[:cap(result)]
			if &full[request] != &allocator.pool[0] {
				t.Fatal("remaining pool is not the returned array suffix")
			}
		}
		if request > 0 && !fresh {
			before := pool[0]
			result[0] = 0x1234
			if pool[0] != 0x1234 {
				t.Fatal("returned counters do not alias the reused prefix")
			}
			result[0] = before
		}
		fmt.Fprintf(&rows, "%d %d %d %t\n", len(result), cap(result), len(allocator.pool), fresh)
	}
	for _, capacity := range []int{0, 1, 7, 8191, 8192, 8193, 16383, 16384} {
		for _, request := range []int{-1, 0, 1, capacity - 1, capacity, capacity + 1, 8191, 8192, 8193} {
			observe(capacity, request)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			capacity := random.IntN(len(backing) + 1)
			request := random.IntN(capacity + 1)
			if j%113 == 0 {
				request = capacity + 1 + random.IntN(10)
			}
			if j%127 == 0 {
				request = -1
			}
			observe(capacity, request)
		}
	}
	var allocator BatchCounterAlloc
	a := allocator.AllocateCounters(2)
	b := allocator.AllocateCounters(2)
	a[0] = 1
	b[0] = 2
	if a[0] != 1 || b[0] != 2 || &a[:cap(a)][2] != &b[0] {
		t.Fatal("successive allocations did not cut disjoint views from the same pool")
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CALLOC_ALLOCATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
