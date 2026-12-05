package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerRecordSelection(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_RECORD_SELECTION"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "decls.go", `package fixture
type T struct { F int; G bool }
type E struct { Lead string; T }
func (T) M() string { return "" }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(Config).Check("probe/selection", fs, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	named := pkg.Scope().Lookup("T").Type().(*Named)
	embedded := pkg.Scope().Lookup("E").Type()
	ptr := NewPointer(named)
	layout := named.Underlying().(*Struct)
	first, second, method := layout.Field(0), layout.Field(1), named.Method(0)
	objectIDs := map[Object]int{first: 1, second: 2, method: 3}
	receiverIDs := map[Type]int{nil: 0, named: 1, ptr: 2, embedded: 3}
	entries := []Selection{
		{FieldVal, named, first, []int{0}, false},
		{FieldVal, ptr, first, []int{0}, true},
		{FieldVal, embedded, first, []int{1, 0}, false},
		{MethodVal, named, method, []int{0}, false},
		{MethodExpr, ptr, method, []int{0}, true},
		{FieldVal, nil, first, nil, false},
		{FieldVal, nil, second, []int{}, false},
	}
	var nodes []*ast.SelectorExpr
	for range 3 {
		expr, err := parser.ParseExprFrom(fs, "selector.go", "x.F", 0)
		if err != nil {
			t.Fatal(err)
		}
		nodes = append(nodes, expr.(*ast.SelectorExpr))
	}
	flag := func(x bool) int {
		if x {
			return 1
		}
		return 0
	}
	run := func(uses, selections bool, init, firstEntry, secondEntry, secondNode int) {
		t.Helper()
		info := &Info{}
		if uses {
			info.Uses = make(map[*ast.Ident]Object)
		}
		if selections {
			info.Selections = make(map[*ast.SelectorExpr]*Selection)
		}
		check := NewChecker(nil, fs, pkg, info)
		pathRefs := make(map[*int]int)
		pathID := func(path []int) int {
			if path == nil {
				return -1
			}
			if len(path) == 0 {
				return 0
			}
			id := pathRefs[&path[0]]
			if id == 0 {
				t.Fatal("selection path did not retain the supplied slice reference")
			}
			return id
		}
		snapshot := func() string {
			uses, selections := "-", "-"
			if info.Uses != nil {
				fields := make([]string, len(nodes))
				count := 0
				for i, node := range nodes {
					slot := len(nodes) - 1 - i
					fields[slot] = "_"
					if obj := info.Uses[node.Sel]; obj != nil {
						id := objectIDs[obj]
						if id == 0 {
							t.Fatalf("unexpected recorded object %v", obj)
						}
						fields[slot] = strconv.Itoa(id)
						count++
					}
				}
				if count != len(info.Uses) {
					t.Fatal("extra use entries beyond the supplied identifier nodes")
				}
				uses = strings.Join(fields, ",")
			}
			if info.Selections != nil {
				fields := make([]string, len(nodes))
				count := 0
				for i, node := range nodes {
					fields[i] = "_"
					if sel := info.Selections[node]; sel != nil {
						recv, ok := receiverIDs[sel.Recv()]
						obj := objectIDs[sel.Obj()]
						if !ok || obj == 0 {
							t.Fatalf("unexpected recorded receiver or object")
						}
						fields[i] = fmt.Sprintf("%d/%d/%d/%d/%d/%t", sel.Kind(), recv, obj,
							pathID(sel.Index()), len(sel.Index()), sel.Indirect())
						count++
					}
				}
				if count != len(info.Selections) {
					t.Fatal("extra selection entries beyond the supplied selector nodes")
				}
				selections = strings.Join(fields, ",")
			}
			return uses + ":" + selections
		}
		fmt.Fprintf(rows, "%d %d", flag(uses), flag(selections))
		var snapshots []string
		for i, selection := range []int{init, firstEntry, secondEntry} {
			node := []int{2, 0, secondNode}[i]
			entry := entries[selection]
			path := slices.Clone(entry.index)
			if len(path) != 0 {
				pathRefs[&path[0]] = i + 1
			}
			fmt.Fprintf(rows, " %d %d %d %d %d %d %d %d", node, len(nodes)-1-node, entry.kind,
				receiverIDs[entry.recv], objectIDs[entry.obj], pathID(path), len(path), flag(entry.indirect))
			check.recordSelection(nodes[node], entry.kind, entry.recv, entry.obj, path, entry.indirect)
			if selection := info.Selections[nodes[node]]; selection != nil {
				if !slices.Equal(selection.Index(), entry.index) {
					t.Fatal("selection path contents differ from the supplied path")
				}
				if len(path) > 0 {
					path[0]++
					if selection.Index()[0] != path[0] {
						t.Fatal("selection did not observe a change through its retained path")
					}
					path[0]--
				}
			}
			snapshots = append(snapshots, snapshot())
		}
		fmt.Fprintf(rows, "|%s\n", strings.Join(snapshots, ";"))
	}
	for _, uses := range []bool{false, true} {
		for _, selections := range []bool{false, true} {
			for first := range entries {
				for second := range entries {
					for node := 0; node < 2; node++ {
						run(uses, selections, 0, first, second, node)
					}
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
