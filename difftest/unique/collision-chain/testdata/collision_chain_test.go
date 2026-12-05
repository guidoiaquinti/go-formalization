package unique

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unsafe"
	"weak"
)

func TestGoLeanUniqueCollisionChain(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_UNIQUE_COLLISION_CHAIN_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, want, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing expected state", i)
		}
		var n, live, pattern, query, weakIndex, depth, present int
		var hash uintptr
		if _, err := fmt.Sscan(input, &n, &live, &pattern, &query, &weakIndex, &hash, &depth, &present); err != nil {
			t.Fatal(err)
		}
		nodes := make([]*entry[int], n)
		strong := make([]*int, n)
		var head *entry[int]
		for j := n - 1; j >= 0; j-- {
			if live&(1<<j) != 0 {
				nodes[j], strong[j], _ = newEntryNode((pattern+5*j)%7, uintptr(j+1))
			} else {
				nodes[j] = &entry[int]{node: node[int]{isEntry: true}, hash: uintptr(j + 1)}
			}
			nodes[j].overflow.Store(head)
			head = nodes[j]
		}
		identity := func(p *int) int {
			if p == nil {
				return 0
			}
			for j, v := range strong {
				if p == v {
					return j + 1
				}
			}
			t.Fatalf("case %d: pointer not in chain", i)
			return 0
		}
		value, wp := head.lookup(query)
		id := identity(value)
		if (id == 0 && wp != (weak.Pointer[int]{})) ||
			(id > 0 && wp != nodes[id-1].key) {
			t.Fatalf("case %d: lookup returned the wrong weak reference", i)
		}
		var probe weak.Pointer[int]
		other := new(int)
		switch {
		case weakIndex > 0 && weakIndex <= n:
			probe = nodes[weakIndex-1].key
		case weakIndex > n:
			probe = weak.Make(other)
		}
		has := head.hasWeakPointer(probe)
		m := newCanonMap[int]()
		root := m.root.Load()
		initial := root != nil && !root.isEntry && root.parent == nil && root.empty() &&
			!root.dead.Load() && m.hash != nil && m.Load(query) == nil
		m.hash = func(unsafe.Pointer, uintptr) uintptr { return hash }
		branch := root
		for j := 0; j < depth; j++ {
			slot := (hash >> uint(60-4*j)) & 15
			next := newIndirectNode(branch)
			branch.children[slot].Store(&next.node)
			branch = next
		}
		if present != 0 && head != nil {
			branch.children[(hash>>uint(60-4*depth))&15].Store(&head.node)
		}
		loaded := identity(m.Load(query))
		var kept []string
		branch.mu.Lock()
		for p := head.prune(); p != nil; p = p.overflow.Load() {
			kept = append(kept, strconv.FormatUint(uint64(p.hash), 10))
		}
		branch.mu.Unlock()
		got := fmt.Sprintf("%d|%t|%d|%s|%t", id, has, loaded, strings.Join(kept, ","), initial)
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
		runtime.KeepAlive(strong)
		runtime.KeepAlive(other)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
