package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func invokeComputeMethodSets(r *reader) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	r.computeMethodSets()
	return false
}

func TestGoLeanComputeMethodSets(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COMPUTE_METHOD_SETS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(f)
	emit := func(row []int) {
		structs, declared, pointers, shadowed := row[0], row[3], row[4], row[5]
		has := func(mask, bit int) bool { return mask&(1<<bit) != 0 }
		names := []string{"A", "B", "C"}
		r := reader{
			types: make(map[string]*namedType), shadowedPredecl: make(map[string]bool),
			fixmap: make(map[string][]*ast.InterfaceType),
		}
		nodes := make([]*namedType, len(names))
		originals := make([]*Func, len(names))
		for i, name := range names {
			node := &namedType{name: name, isStruct: has(structs, i), methods: make(methodSet)}
			if has(declared, i) {
				var ty ast.Expr = ast.NewIdent(name)
				receiver := name
				if has(pointers, i) {
					ty = &ast.StarExpr{X: ty}
					receiver = "*" + name
				}
				method := &Func{
					Name: "X", Doc: name, Orig: receiver, Recv: receiver,
					Decl: &ast.FuncDecl{Name: ast.NewIdent("X"), Recv: &ast.FieldList{
						List: []*ast.Field{{Type: ty}},
					}},
				}
				originals[i], node.methods["X"] = method, method
			}
			nodes[i], r.types[name] = node, node
		}
		for i, edge := range row[1:3] {
			if edge != 0 {
				nodes[i].embedded = embeddedSet{nodes[i+1]: edge == 2}
			}
		}

		labels := []string{"int", "error", "keep"}
		target := &ast.InterfaceType{Methods: &ast.FieldList{}, Incomplete: row[6] == 1}
		ids := make(map[*ast.Field]int)
		var wantFields []string
		wantIncomplete := target.Incomplete
		for i, cell := range row[7:] {
			field := &ast.Field{Type: ast.NewIdent(labels[cell%3])}
			if cell >= 3 {
				field.Names = []*ast.Ident{ast.NewIdent("Named")}
			}
			target.Methods.List = append(target.Methods.List, field)
			ids[field] = i + 1
			if cell < 3 && cell < 2 && has(shadowed, cell) {
				wantIncomplete = true
			} else {
				wantFields = append(wantFields, strconv.Itoa(i+1))
			}
		}
		for i, name := range labels[:2] {
			if has(shadowed, i) {
				r.shadowedPredecl[name] = false // Ranging uses key presence.
			}
			r.fixmap[name] = []*ast.InterfaceType{target, target}
			if i == 0 && row[6] == 2 {
				r.fixmap[name] = []*ast.InterfaceType{target, nil, target}
			}
		}
		panicked := invokeComputeMethodSets(&r)
		if panicked != (row[6] == 2 && has(shadowed, 0)) {
			t.Fatalf("row %v: unexpected panic status %v", row, panicked)
		}

		var methods []string
		for i, node := range nodes {
			origin, level, sticky := i, 0, false
			if originals[i] == nil && has(structs, i) {
				for child := i + 1; child < len(nodes) && row[child] != 0; child++ {
					sticky = sticky || row[child] == 2
					if originals[child] != nil {
						origin, level = child, child-i
						break
					}
				}
			}
			actual := node.methods["X"]
			want := "-"
			got := "-"
			if original := originals[origin]; original != nil {
				receiver := node.name
				if !sticky && has(pointers, origin) {
					receiver = "*" + receiver
				}
				want = fmt.Sprintf("%s,%s,%s,%d", names[origin], receiver, original.Orig, level)
				if actual == nil || (actual == original) != (level == 0) {
					t.Fatalf("row %v: wrong preserved/promoted method identity at %s", row, node.name)
				}
			}
			if actual != nil {
				got = fmt.Sprintf("%s,%s,%s,%d", actual.Doc, actual.Recv, actual.Orig, actual.Level)
			}
			if got != want {
				t.Fatalf("row %v: %s method %q, want %q", row, node.name, got, want)
			}
			methods = append(methods, got)
		}
		actualFields := make([]string, len(target.Methods.List))
		for i, field := range target.Methods.List {
			actualFields[i] = strconv.Itoa(ids[field])
		}
		actual := strings.Join(actualFields, ",")
		if actual != strings.Join(wantFields, ",") || target.Incomplete != wantIncomplete {
			t.Fatalf("row %v: fields %s and incomplete=%v, want %v and %v",
				row, actual, target.Incomplete, wantFields, wantIncomplete)
		}
		for i, x := range row {
			if i != 0 {
				fmt.Fprint(out, " ")
			}
			fmt.Fprint(out, x)
		}
		incomplete := 0
		if target.Incomplete {
			incomplete = 1
		}
		status := "ok"
		if panicked {
			status = "panic"
		}
		fmt.Fprintf(out, "~%s:%s:%d:%s\n", status, strings.Join(methods, "|"), incomplete, actual)
	}
	fixed := [][]int{
		{0, 0, 0, 0, 0, 0, 0}, {0, 1, 1, 4, 4, 0, 0},
		{1, 1, 1, 4, 4, 0, 0}, {1, 2, 1, 4, 4, 0, 0},
		{3, 1, 1, 4, 4, 0, 0}, {3, 1, 2, 6, 6, 0, 0},
		{3, 1, 1, 7, 7, 0, 0}, {3, 0, 1, 4, 4, 1, 0, 0, 3, 1},
		{3, 1, 1, 4, 4, 3, 0, 0, 1, 2, 3, 4, 5},
		{0, 0, 0, 0, 0, 2, 1, 0, 1, 2}, {3, 1, 1, 4, 4, 1, 2, 0, 1},
		{7, 0, 0, 0, 0, 0, 2, 0, 1},
	}
	for _, row := range fixed {
		emit(row)
	}
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			row := []int{rng.IntN(8), rng.IntN(3), rng.IntN(3), rng.IntN(8),
				rng.IntN(8), rng.IntN(4), rng.IntN(2)}
			for range rng.IntN(12) {
				row = append(row, rng.IntN(6))
			}
			emit(row)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
