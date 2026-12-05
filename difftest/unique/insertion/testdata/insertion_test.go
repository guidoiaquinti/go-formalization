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
)

func TestGoLeanUniqueInsertion(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_UNIQUE_INSERTION_CASES"))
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
		var x, y, z int64
		var a, b, c uintptr
		var dead int
		if _, err := fmt.Sscan(input, &x, &y, &z, &a, &b, &c, &dead); err != nil {
			t.Fatal(err)
		}
		m := newCanonMap[int64]()
		identity := make(map[*int64]int)
		var render func(*node[int64], *indirect[int64]) string
		render = func(n *node[int64], parent *indirect[int64]) string {
			if n.isEntry {
				var chain []string
				for e := n.entry(); e != nil; e = e.overflow.Load() {
					key := e.key.Value()
					id, ok := identity[key]
					if key == nil || !ok {
						t.Fatalf("case %d: unexpected leaf pointer", i)
					}
					chain = append(chain, strconv.Itoa(id))
				}
				return "L" + strings.Join(chain, ",")
			}
			branch := n.indirect()
			if branch.parent != parent || branch.dead.Load() {
				t.Fatalf("case %d: wrong branch parent or dead flag", i)
			}
			var children []string
			for j := range branch.children {
				if child := branch.children[j].Load(); child != nil {
					children = append(children, fmt.Sprintf("%d:%s", j, render(child, branch)))
				}
			}
			return "B(" + strings.Join(children, ";") + ")"
		}
		parent := newIndirectNode[int64](nil)
		e1, p1, _ := newEntryNode(x, a)
		e2, p2, _ := newEntryNode(y, b)
		identity[p1], identity[p2] = 1, 2
		expanded := render(m.expand(e1, e2, b, 64, parent), parent)
		if dead == 1 {
			e := &entry[int64]{node: node[int64]{isEntry: true}, hash: a}
			m.root.Load().children[a>>60].Store(&e.node)
		}
		m.hash = func(p unsafe.Pointer, _ uintptr) uintptr {
			switch *(*int64)(p) {
			case x:
				return a
			case y:
				return b
			default:
				return c
			}
		}
		pointers := make([]*int64, 0, 3)
		var ids []string
		for j, key := range []int64{x, y, z} {
			p := m.LoadOrStore(key)
			if p == nil || *p != key || m.Load(key) != p {
				t.Fatalf("case %d: wrong representative for %d", i, key)
			}
			if _, ok := identity[p]; !ok {
				identity[p] = j + 1
			}
			pointers = append(pointers, p)
			ids = append(ids, strconv.Itoa(identity[p]))
		}
		got := expanded + "|" + strings.Join(ids, ",") + "|" + render(&m.root.Load().node, nil)
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
		runtime.KeepAlive(p1)
		runtime.KeepAlive(p2)
		runtime.KeepAlive(pointers)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
