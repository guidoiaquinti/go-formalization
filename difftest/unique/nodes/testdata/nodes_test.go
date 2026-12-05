package unique

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

func nodeCastAllowed(cast func(), message string) (allowed bool) {
	defer func() {
		if r := recover(); r != nil {
			if r != message {
				panic(r)
			}
			allowed = false
		}
	}()
	cast()
	return true
}

func TestGoLeanUniqueNodes(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_UNIQUE_NODES_CASES"))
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
		var key int64
		var hash uintptr
		var hasParent, mask int
		if _, err := fmt.Sscan(input, &key, &hash, &hasParent, &mask); err != nil {
			t.Fatal(err)
		}
		e, strong, weak := newEntryNode(key, hash)
		if strong == nil || weak.Value() != strong || e.key != weak || *strong != key {
			t.Fatalf("case %d: incorrect entry references", i)
		}
		var parent *indirect[int64]
		if hasParent == 1 {
			parent = newIndirectNode[int64](nil)
		}
		branch := newIndirectNode(parent)
		if branch.parent != parent {
			t.Fatalf("case %d: parent identity changed", i)
		}
		eEntry := nodeCastAllowed(func() {
			if e.node.entry() != e {
				t.Fatalf("case %d: entry identity changed", i)
			}
		}, "called entry on non-entry node")
		eIndirect := nodeCastAllowed(func() { e.node.indirect() }, "called indirect on entry node")
		bEntry := nodeCastAllowed(func() { branch.node.entry() }, "called entry on non-entry node")
		bIndirect := nodeCastAllowed(func() {
			if branch.node.indirect() != branch {
				t.Fatalf("case %d: indirect identity changed", i)
			}
		}, "called indirect on entry node")
		empty := branch.empty()
		for j := range branch.children {
			if mask&(1<<j) != 0 {
				branch.children[j].Store(&e.node)
			}
		}
		got := fmt.Sprintf("%d|%d|%t|%t|%t|%t|%t|%t|%t|%t|%t", *strong, e.hash,
			e.overflow.Load() != nil, eEntry, eIndirect, branch.parent != nil, branch.dead.Load(), empty,
			bEntry, bIndirect, branch.empty())
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
		runtime.KeepAlive(strong)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
