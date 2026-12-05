package unique

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"weak"
)

func TestGoLeanUniqueCleanup(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_UNIQUE_CLEANUP_CASES"))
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
		var n, live, depth, keep, probe int
		var hash uintptr
		if _, err := fmt.Sscan(input, &n, &live, &hash, &depth, &keep, &probe); err != nil {
			t.Fatal(err)
		}
		m := newCanonMap[int]()
		branch := m.root.Load()
		path := []*indirect[int]{branch}
		sibling, siblingKey, _ := newEntryNode(0, 100)
		for j := 0; j <= depth; j++ {
			slot := (hash >> uint(60-4*j)) & 15
			if j == keep {
				branch.children[(slot+1)%16].Store(&sibling.node)
			}
			if j < depth {
				next := newIndirectNode(branch)
				branch.children[slot].Store(&next.node)
				branch = next
				path = append(path, branch)
			}
		}
		var head *entry[int]
		var strong []*int
		for j := n - 1; j >= 0; j-- {
			var e *entry[int]
			if live&(1<<j) != 0 {
				var key *int
				e, key, _ = newEntryNode(j, uintptr(j+1))
				strong = append(strong, key)
			} else {
				e = &entry[int]{node: node[int]{isEntry: true}, hash: uintptr(j + 1)}
			}
			e.overflow.Store(head)
			head = e
		}
		if head != nil {
			branch.children[(hash>>uint(60-4*depth))&15].Store(&head.node)
		}
		var target weak.Pointer[int]
		probeKey := new(int)
		// A zero weak pointer models an expired entry. The alternate probe
		// is absent from the trie, so cleanup must leave the tree untouched.
		if probe != 0 {
			target = weak.Make(probeKey)
		}
		m.cleanup(hash, target)
		dead := 0
		for _, node := range path {
			if node.dead.Load() {
				dead++
			} else if dead != 0 {
				t.Fatalf("case %d: dead nodes are not a suffix", i)
			}
		}
		var render func(*node[int], *indirect[int]) string
		render = func(n *node[int], parent *indirect[int]) string {
			if n.isEntry {
				var chain []string
				for e := n.entry(); e != nil; e = e.overflow.Load() {
					chain = append(chain, strconv.FormatUint(uint64(e.hash), 10))
				}
				return "L" + strings.Join(chain, ",")
			}
			branch := n.indirect()
			if branch.parent != parent || branch.dead.Load() {
				t.Fatalf("case %d: reachable branch has wrong parent or dead flag", i)
			}
			var children []string
			for j := range branch.children {
				if child := branch.children[j].Load(); child != nil {
					children = append(children, fmt.Sprintf("%d:%s", j, render(child, branch)))
				}
			}
			return "B(" + strings.Join(children, ";") + ")"
		}
		got := fmt.Sprintf("%d|%s", dead, render(&m.root.Load().node, nil))
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
		runtime.KeepAlive(strong)
		runtime.KeepAlive(siblingKey)
		runtime.KeepAlive(probeKey)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
