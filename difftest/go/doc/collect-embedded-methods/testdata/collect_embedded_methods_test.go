package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
)

type leanEmbeddedNode struct {
	edges   []int  // 0 absent, 1 value, 2 pointer
	methods [2]int // 0 absent, 1 value, 2 pointer, 3 already promoted
}

func TestGoLeanCollectEmbeddedMethods(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COLLECT_EMBEDDED_METHODS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	encode := func(values []int) int {
		out := 0
		for i, v := range values {
			out += v << (2 * i)
		}
		return out
	}
	run := func(profiles []leanEmbeddedNode, alias, pointer bool, level, mapMode int, hasRoot bool, visitedModes []int) {
		n := len(profiles)
		rootID := 0
		if !hasRoot {
			rootID = n
		}
		fmt.Fprintf(w, "%d %d %d %d %d %d %d", n, bit(alias), bit(pointer), level, encode(visitedModes), mapMode, rootID)
		nodes := make([]*namedType, n+1)
		for i := range n {
			nodes[i] = &namedType{methods: make(methodSet), embedded: make(embeddedSet)}
		}
		names := [2]string{"X", "Y"}
		sources := make(map[string]*Func)
		for i, b := range profiles {
			fmt.Fprintf(w, " -9 %d %d %d", encode(b.edges), b.methods[0], b.methods[1])
			for j, mode := range b.edges {
				if mode != 0 {
					nodes[i].embedded[nodes[j]] = mode == 2
				}
			}
			for key, mode := range b.methods {
				if mode == 0 {
					continue
				}
				var expr ast.Expr = &ast.Ident{Name: "T", NamePos: 9}
				orig := "T"
				if mode == 2 {
					expr = &ast.StarExpr{Star: 8, X: expr}
					orig = "*T"
				}
				doc := strconv.Itoa(1 + key + 2*i)
				d := &ast.FuncDecl{Name: ast.NewIdent(names[key]), Recv: &ast.FieldList{List: []*ast.Field{{Type: expr}}}}
				m := &Func{Name: names[key], Doc: doc, Recv: orig, Orig: orig, Decl: d}
				if mode == 3 {
					m.Level = 2
				}
				nodes[i].methods[m.Name] = m
				sources[doc] = m
			}
		}
		var methods methodSet
		if mapMode != 1 {
			methods = make(methodSet)
			if alias {
				methods = nodes[0].methods
			}
		}
		var visited embeddedSet
		if mapMode != 2 {
			visited = make(embeddedSet)
			for i, mode := range visitedModes {
				if mode > 0 {
					visited[nodes[i]] = mode == 2
				}
			}
		}
		wantVisited := append([]int(nil), visitedModes...)
		type candidate struct {
			doc, recv, orig string
			level           int
			original        bool
		}
		var candidates [2][]candidate
		if alias && mapMode != 1 {
			for i, name := range names {
				if m := methods[name]; m != nil {
					candidates[i] = append(candidates[i], candidate{m.Doc, m.Recv, m.Orig, m.Level, true})
				}
			}
		}
		wantPanic := mapMode == 2 || !hasRoot
		var enumerate func(int, uint, bool, int)
		enumerate = func(id int, path uint, ptr bool, depth int) {
			for child, edge := range profiles[id].edges {
				if edge == 0 {
					continue
				}
				inherited := ptr || edge == 2
				for key, kind := range profiles[child].methods {
					if kind == 0 || kind == 3 {
						continue
					}
					if methods == nil {
						wantPanic = true
						return
					}
					origin := "T"
					recv := "Root"
					if kind == 2 {
						origin = "*T"
						if !inherited {
							recv = "*Root"
						}
					}
					candidates[key] = append(candidates[key], candidate{strconv.Itoa(1 + key + 2*child), recv, origin, depth, false})
				}
				if path&(1<<child) == 0 && visitedModes[child] != 2 {
					wantVisited[child] = 0
					enumerate(child, path|(1<<child), inherited, depth+1)
				}
				if wantPanic {
					return
				}
			}
		}
		if !wantPanic {
			enumerate(0, 1, pointer, level)
		}
		if visited != nil {
			if wantPanic {
				wantVisited[rootID] = 2
			} else {
				wantVisited[rootID] = 0
			}
		}
		var r *reader
		panicked := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			r.collectEmbeddedMethods(methods, nodes[rootID], "Root", pointer, level, visited)
			return
		}()
		if panicked != wantPanic {
			t.Fatalf("panic=%v want %v", panicked, wantPanic)
		}
		tag := "ok"
		if panicked {
			tag = "panic"
		}
		fmt.Fprintf(w, "~%s", tag)
		for i, name := range names {
			var best *candidate
			for _, value := range candidates[i] {
				if best == nil || value.level < best.level {
					v := value
					best = &v
					continue
				}
				if value.level == best.level {
					best = &candidate{level: value.level}
				}
			}
			m := methods[name]
			if best == nil {
				if m != nil {
					t.Fatal("unexpected method")
				}
				fmt.Fprint(w, ":-")
				continue
			}
			if m == nil || m.Name != name || m.Doc != best.doc || m.Recv != best.recv || m.Orig != best.orig || m.Level != best.level {
				t.Fatalf("method %s got=%+v want=%+v", name, m, best)
			}
			if best.original && m != sources[best.doc] {
				t.Fatal("direct method lost identity")
			}
			if best.doc == "" && m.Decl != nil {
				t.Fatal("conflict retained a declaration")
			}
			if best.doc != "" && !best.original {
				origin := sources[best.doc]
				if m == origin || m.Decl == origin.Decl || m.Decl.Recv == origin.Decl.Recv ||
					m.Decl.Recv.List[0] == origin.Decl.Recv.List[0] || m.Decl.Name != origin.Decl.Name ||
					recvString(m.Decl.Recv.List[0].Type) != best.recv {
					t.Fatal("receiver clone differs")
				}
			}
			fmt.Fprintf(w, ":%s,%s,%s,%d", m.Doc, m.Recv, m.Orig, m.Level)
		}
		if visited == nil {
			fmt.Fprintln(w, ":-")
			return
		}
		fmt.Fprint(w, ":")
		for i, id := range nodes {
			got := 0
			if value, present := visited[id]; present {
				got = 1 + bit(value)
			}
			if got != wantVisited[i] {
				t.Fatalf("visited node %d got=%d want=%d", i, got, wantVisited[i])
			}
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprint(w, got)
		}
		fmt.Fprintln(w)
	}
	// Panic fixtures choose a single failing step so Go map iteration cannot alter its prefix.
	leaf := leanEmbeddedNode{edges: []int{0}}
	simple := []leanEmbeddedNode{{edges: []int{0, 1}}, {edges: []int{0, 0}, methods: [2]int{2, 3}}}
	run([]leanEmbeddedNode{leaf}, false, false, 1, 0, true, []int{2, 1})
	run([]leanEmbeddedNode{leaf}, false, false, 1, 0, false, []int{0, 0})
	run([]leanEmbeddedNode{leaf}, false, false, 1, 2, true, []int{0, 0})
	run([]leanEmbeddedNode{leaf}, false, false, 1, 1, true, []int{0, 0})
	run(simple, false, false, 1, 1, true, []int{0, 0, 0})
	run(simple, false, false, 1, 0, true, []int{0, 0, 0})
	run(simple, false, true, 1, 0, true, []int{0, 0, 0})
	run(simple, true, false, 1, 0, true, []int{0, 2, 0})
	run([]leanEmbeddedNode{{edges: []int{0, 1}}, {edges: []int{1, 0}, methods: [2]int{1, 2}}}, false, false, 1, 0, true, []int{0, 0, 0})
	diamond := []leanEmbeddedNode{{edges: []int{0, 1, 2, 0}}, {edges: []int{0, 0, 0, 1}}, {edges: []int{0, 0, 0, 1}},
		{edges: []int{0, 0, 0, 0}, methods: [2]int{1, 2}}}
	run(diamond, true, false, 1, 0, true, []int{0, 0, 0, 0, 0})
	run(diamond, false, false, 2, 0, true, []int{0, 2, 0, 0, 1})
	run([]leanEmbeddedNode{{edges: []int{0, 2, 0}}, {edges: []int{0, 0, 1}},
		{edges: []int{0, 0, 0}, methods: [2]int{2, 0}}}, false, false, 1, 0, true, []int{0, 0, 0, 0})
	// A visited child still contributes its direct pointer method, but not
	// the method beyond it. Clearing the marker makes the deeper edge visible.
	chain := []leanEmbeddedNode{
		{edges: []int{0, 1, 0}},
		{edges: []int{0, 0, 1}, methods: [2]int{2, 0}},
		{edges: []int{0, 0, 0}, methods: [2]int{0, 2}},
	}
	run(chain, false, false, 1, 0, true, []int{0, 2, 0, 0})
	run(chain, false, true, 1, 0, true, []int{0, 2, 0, 0})
	chain[0].edges[1] = 2
	run(chain, false, false, 1, 0, true, []int{0, 1, 0, 0})

	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			n := 1 + rng.IntN(5)
			nodes := make([]leanEmbeddedNode, n)
			visited := make([]int, n+1)
			for i := range nodes {
				nodes[i].edges = make([]int, n)
				for j := range nodes[i].edges {
					if rng.IntN(3) == 0 {
						nodes[i].edges[j] = 1 + rng.IntN(2)
					}
				}
				for j := range nodes[i].methods {
					nodes[i].methods[j] = rng.IntN(4)
				}
				if rng.IntN(5) == 0 {
					visited[i] = 1 + rng.IntN(2)
				}
			}
			run(nodes, rng.IntN(2) == 0, rng.IntN(2) == 0, 1+rng.IntN(4), 0, true, visited)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
