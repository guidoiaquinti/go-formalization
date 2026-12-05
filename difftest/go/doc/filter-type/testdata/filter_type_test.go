package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type leanFilterTypeNode struct {
	kind   int
	args   []*leanFilterTypeNode
	params [3][]*leanFilterTypeNode // nil entries represent nil *ast.Field.
	id     int
}

func TestGoLeanFilterType(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_FILTER_TYPE_ROWS"))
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
	run := func(receiver, parentPresent bool, root *leanFilterTypeNode) {
		fmt.Fprintf(w, "%d %d", bit(receiver), bit(parentPresent))
		type leaf struct {
			id         int
			list       *ast.FieldList
			incomplete *bool
			retained   []*ast.Field
		}
		var leaves []leaf
		interfaces := map[*ast.InterfaceType]int{}
		counter := 0
		named := func(name string) *ast.Field {
			return &ast.Field{Names: []*ast.Ident{ast.NewIdent(name)}, Type: ast.NewIdent("int")}
		}
		var build func(*leanFilterTypeNode) ast.Expr
		build = func(node *leanFilterTypeNode) ast.Expr {
			fmt.Fprintf(w, " %d", node.kind)
			switch node.kind {
			case 0:
				return ast.NewIdent("T")
			case 16:
				return (*ast.Ident)(nil)
			case 1:
				return (*ast.ParenExpr)(nil)
			case 2:
				return &ast.ParenExpr{X: build(node.args[0])}
			case 3:
				return &ast.StarExpr{X: build(node.args[0])}
			case 4:
				return &ast.UnaryExpr{Op: token.TILDE, X: build(node.args[0])}
			case 5:
				return &ast.UnaryExpr{Op: token.NOT, X: build(node.args[0])}
			case 6:
				return &ast.BinaryExpr{Op: token.OR, X: build(node.args[0]), Y: build(node.args[1])}
			case 7:
				return &ast.BinaryExpr{Op: token.ADD, X: build(node.args[0]), Y: build(node.args[1])}
			case 8:
				return &ast.ArrayType{Elt: build(node.args[0])}
			case 9:
				return &ast.MapType{Key: build(node.args[0]), Value: build(node.args[1])}
			case 10:
				return &ast.ChanType{Value: build(node.args[0])}
			case 11:
				var lists [3]*ast.FieldList
				for i, params := range node.params {
					if params != nil {
						lists[i] = new(ast.FieldList)
					}
					for _, param := range params {
						if param == nil {
							fmt.Fprint(w, " -1")
							lists[i].List = append(lists[i].List, nil)
							continue
						}
						fmt.Fprint(w, " 1")
						lists[i].List = append(lists[i].List, &ast.Field{Type: build(param)})
					}
					fmt.Fprint(w, " 0")
				}
				return &ast.FuncType{TypeParams: lists[0], Params: lists[1], Results: lists[2]}
			case 12, 13, 14, 15:
				id := 4*counter + node.kind - 12
				counter++
				node.id = id
				fmt.Fprintf(w, " %d", id)
				if node.kind == 14 {
					return &ast.StructType{}
				}
				if node.kind == 15 {
					return &ast.InterfaceType{}
				}
				hidden, visible := named("hidden"), named("Visible")
				alias := "int"
				if node.kind == 12 {
					alias = fmt.Sprintf("Emb%d", id)
				}
				embed := &ast.Field{Type: ast.NewIdent(alias)}
				members := &ast.FieldList{List: []*ast.Field{embed, hidden, visible}}
				retained := []*ast.Field{embed, visible}
				if node.kind == 12 {
					result := &ast.StructType{Fields: members}
					leaves = append(leaves, leaf{id, members, &result.Incomplete, retained})
					return result
				}
				result := &ast.InterfaceType{Methods: members}
				interfaces[result] = id
				leaves = append(leaves, leaf{id, members, &result.Incomplete, retained})
				return result
			default:
				return &ast.Ellipsis{Elt: build(node.args[0])}
			}
		}
		typ := build(root)
		var r *reader
		var parent *namedType
		if receiver {
			r = &reader{types: map[string]*namedType{}}
		}
		if parentPresent {
			parent = &namedType{embedded: make(embeddedSet)}
		}
		var wantFiltered, wantEmbedded, wantRemembered []int
		var interpret func(*leanFilterTypeNode, bool) bool
		interpret = func(node *leanFilterTypeNode, hasParent bool) bool {
			switch node.kind {
			case 0, 5, 7, 14, 15, 16, 17:
				return false
			case 1:
				return true
			case 2, 3, 4, 8, 10:
				return interpret(node.args[0], false)
			case 6, 9:
				return interpret(node.args[0], false) || interpret(node.args[1], false)
			case 11:
				for _, params := range node.params {
					for _, param := range params {
						if param == nil || interpret(param, false) {
							return true
						}
					}
				}
			case 12:
				if hasParent && !receiver {
					return true
				}
				wantFiltered = append(wantFiltered, node.id)
				if hasParent {
					wantEmbedded = append(wantEmbedded, node.id)
				}
			case 13:
				if !receiver {
					return true
				}
				wantFiltered = append(wantFiltered, node.id)
				wantRemembered = append(wantRemembered, node.id)
				if hasParent {
					wantEmbedded = append(wantEmbedded, node.id)
				}
			}
			return false
		}
		wantPanic := interpret(root, parentPresent)
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			r.filterType(parent, typ)
			return
		}()
		if failed != wantPanic {
			t.Fatalf("panic=%v want %v", failed, wantPanic)
		}
		var filtered, marked, embedded, remembered []int
		for _, leaf := range leaves {
			if len(leaf.list.List) != 3 {
				if !slices.Equal(leaf.list.List, leaf.retained) {
					t.Fatal("field filtering differs")
				}
				filtered = append(filtered, leaf.id)
			}
			if *leaf.incomplete {
				marked = append(marked, leaf.id)
			}
		}
		if r != nil {
			if len(r.types) != len(wantEmbedded) {
				t.Fatal("unexpected type map entry")
			}
			for _, iface := range r.fixmap["int"] {
				id, known := interfaces[iface]
				if !known {
					t.Fatal("unexpected interface identity")
				}
				remembered = append(remembered, id)
			}
		}
		if parent != nil {
			for owner, pointer := range parent.embedded {
				id, err := strconv.Atoi(strings.TrimPrefix(owner.name, "Emb"))
				if owner.name == "int" && root.kind == 13 {
					id, err = root.id, nil
				}
				if err != nil || pointer || r.types[owner.name] != owner {
					t.Fatal("embedded owner differs")
				}
				embedded = append(embedded, id)
			}
			slices.Sort(embedded)
		}
		if !slices.Equal(filtered, wantFiltered) || !slices.Equal(marked, wantFiltered) ||
			!slices.Equal(embedded, wantEmbedded) || !slices.Equal(remembered, wantRemembered) {
			t.Fatalf("filtered=%v marked=%v embed=%v remember=%v want %v/%v/%v", filtered, marked, embedded, remembered, wantFiltered, wantEmbedded, wantRemembered)
		}
		wire := func(ids []int) string {
			out := make([]string, len(ids))
			for i, id := range ids {
				out[i] = strconv.Itoa(id)
			}
			return strings.Join(out, ",")
		}
		status := "ok"
		if failed {
			status = "panic"
		}
		fmt.Fprintf(w, "~%s:%s:%s:%s:%s\n", status, wire(filtered), wire(marked), wire(embedded), wire(remembered))
	}
	node := func(kind int, args ...*leanFilterTypeNode) *leanFilterTypeNode {
		return &leanFilterTypeNode{kind: kind, args: args}
	}
	run(false, false, node(0))
	run(false, true, node(16))
	run(true, true, node(12))
	run(false, true, node(12))
	run(false, true, node(3, node(12)))
	run(true, true, node(6, node(13), node(12)))
	run(true, true, node(7, node(13), node(12)))
	run(true, true, node(9, node(12), node(1)))
	run(true, true, node(9, node(1), node(12)))
	run(true, true, &leanFilterTypeNode{kind: 11, params: [3][]*leanFilterTypeNode{{node(13)}, {node(12), nil}, {node(13)}}})
	run(true, true, &leanFilterTypeNode{kind: 11, params: [3][]*leanFilterTypeNode{{node(13)}, {node(12)}, {node(13)}}})
	run(false, true, node(17, node(1)))
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		var generate func(int) *leanFilterTypeNode
		generate = func(depth int) *leanFilterTypeNode {
			kind := rng.IntN(18)
			if depth == 0 && kind > 1 && kind < 12 {
				kind = 12 + rng.IntN(5)
			}
			if depth == 0 && kind == 17 {
				kind = 0
			}
			result := node(kind)
			switch kind {
			case 2, 3, 4, 5, 8, 10, 17:
				result.args = []*leanFilterTypeNode{generate(depth - 1)}
			case 6, 7, 9:
				result.args = []*leanFilterTypeNode{generate(depth - 1), generate(depth - 1)}
			case 11:
				for i := range result.params {
					if rng.IntN(3) == 0 {
						continue
					}
					result.params[i] = make([]*leanFilterTypeNode, rng.IntN(4))
					for j := range result.params[i] {
						if rng.IntN(9) != 0 {
							result.params[i][j] = generate(depth - 1)
						}
					}
				}
			}
			return result
		}
		for range 20000 {
			run(rng.IntN(3) != 0, rng.IntN(2) == 0, generate(3))
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
