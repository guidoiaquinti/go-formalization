package types

import (
	"fmt"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanCleanupFunc func()

func (run goLeanCleanupFunc) cleanup() { run() }

func TestGoLeanCheckerCleanup(t *testing.T) {
	var rows strings.Builder
	record := func(children [][]int, roots []int, emptyNonNil bool) {
		t.Helper()
		pkg := NewPackage("example.org/fixture", "fixture")
		check := NewChecker(nil, token.NewFileSet(), pkg, nil)
		ctx := NewContext()
		check.ctxt = ctx
		cleaners := make([]cleaner, len(children))
		named := make([]*Named, len(children))
		var calls []string
		for id, spawned := range children {
			obj := NewTypeName(token.NoPos, pkg, fmt.Sprintf("Named%d", id), nil)
			named[id] = NewNamed(obj, Typ[Int], nil)
			named[id].check = check
			cleaners[id] = goLeanCleanupFunc(func() {
				calls = append(calls, strconv.Itoa(id))
				if named[id].check != check {
					t.Fatalf("cleaner %d did not start as owned by the checker", id)
				}
				named[id].cleanup()
				for _, next := range spawned {
					check.cleaners = append(check.cleaners, cleaners[next])
				}
			})
		}
		if len(roots) > 0 || emptyNonNil {
			check.cleaners = make([]cleaner, 0, len(roots))
		}
		for _, root := range roots {
			check.cleaners = append(check.cleaners, cleaners[root])
		}
		check.cleanup()
		state := "pending"
		if check.cleaners == nil {
			state = "nil"
		}
		for id, typ := range named {
			if typ.check != nil || typ.Underlying() != Typ[Int] {
				t.Fatalf("named cleaner %d did not detach from its checker", id)
			}
		}
		if check.ctxt != ctx || check.pkg != pkg {
			t.Fatal("cleanup changed unrelated checker identity")
		}
		first := len(calls)
		check.cleanup()
		if check.cleaners != nil || len(calls) != first {
			t.Fatal("second cleanup ran callbacks or recreated the queue")
		}
		fmt.Fprintf(&rows, "%d %d", len(children), len(roots))
		for _, root := range roots {
			fmt.Fprintf(&rows, " %d", root)
		}
		for _, spawned := range children {
			fmt.Fprintf(&rows, " %d", len(spawned))
			for _, next := range spawned {
				fmt.Fprintf(&rows, " %d", next)
			}
		}
		fmt.Fprintf(&rows, "|%s:%s\n", state, strings.Join(calls, ","))
	}
	record(nil, nil, true)
	for nodes, profiles := 0, 1; nodes <= 5; nodes, profiles = nodes+1, profiles*(nodes+1) {
		for code := range profiles {
			children := make([][]int, nodes)
			var roots []int
			for child := range nodes {
				parent := code%(child+1) - 1
				code /= child + 1
				if parent < 0 {
					roots = append(roots, child)
				} else {
					children[parent] = append(children[parent], child)
				}
			}
			record(children, roots, false)
		}
	}
	record([][]int{{3, 4, 5, 6}, {7, 8}, {9}, {10, 11}, {12}, nil, nil, nil, nil, nil, nil, nil, nil},
		[]int{0, 1, 2}, false)

	// A genuine Named also implements the cleaner interface directly.
	pkg := NewPackage("example.org/direct", "direct")
	check := NewChecker(nil, token.NewFileSet(), pkg, nil)
	named := NewNamed(NewTypeName(token.NoPos, pkg, "Direct", nil), Typ[Int], nil)
	named.check = check
	check.cleaners = []cleaner{named}
	check.cleanup()
	if named.check != nil || check.cleaners != nil {
		t.Fatal("cleanup did not detach the direct Named cleaner and clear the queue")
	}

	if err := os.WriteFile(os.Getenv("GOLEAN_CHECKER_CLEANUP_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
