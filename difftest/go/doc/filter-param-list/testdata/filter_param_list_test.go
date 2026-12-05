package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFilterParamList(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_FILTER_PARAM_LIST_ROWS"))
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
	run := func(receiver, present, initial bool, length int, ids ...int) {
		fmt.Fprintf(w, "%d %d %d %d", bit(receiver), bit(present), length, bit(initial))
		makeStruct := func() *ast.StructType {
			return &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{
				{Names: []*ast.Ident{ast.NewIdent("hidden")}, Type: ast.NewIdent("int")},
				{Names: []*ast.Ident{ast.NewIdent("Visible")}, Type: ast.NewIdent("int")},
			}}}
		}
		makeInterface := func() *ast.InterfaceType {
			return &ast.InterfaceType{Methods: &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("int")}}}}
		}
		first, second, ifaceA, ifaceB := makeStruct(), makeStruct(), makeInterface(), makeInterface()
		firstVisible, secondVisible := first.Fields.List[1], second.Fields.List[1]
		function := &ast.FuncType{Params: &ast.FieldList{List: []*ast.Field{{Type: second}}},
			Results: &ast.FieldList{List: []*ast.Field{{Type: ifaceA}}}}
		types := []ast.Expr{nil, first, second, ifaceA, ifaceB, (*ast.ParenExpr)(nil),
			ast.NewIdent("T"), &ast.StarExpr{X: first}, function}
		sentinel := &namedType{name: "sentinel"}
		var r *reader
		var fixmap map[string][]*ast.InterfaceType
		if receiver {
			r = &reader{types: map[string]*namedType{"sentinel": sentinel}}
			if initial {
				fixmap = map[string][]*ast.InterfaceType{"int": {ifaceB}}
				r.fixmap = fixmap
			}
		}
		var fields *ast.FieldList
		backing := make([]*ast.Field, len(ids))
		names := []*ast.Ident{ast.NewIdent("irrelevant")}
		for i, id := range ids {
			fmt.Fprintf(w, " %d", id)
			if id >= 0 {
				backing[i] = &ast.Field{Names: names, Type: types[id]}
			}
		}
		original := slices.Clone(backing)
		if present {
			fields = &ast.FieldList{Opening: 12, Closing: 13, List: backing[:length]}
		}
		wantFailed, wantFirst, wantSecond := false, false, false
		var wantRemember []*ast.InterfaceType
		if initial {
			wantRemember = append(wantRemember, ifaceB)
		}
		if present {
			for _, id := range ids[:length] {
				switch id {
				case -1, 5:
					wantFailed = true
				case 1, 7:
					wantFirst = true
				case 2:
					wantSecond = true
				case 3, 4, 8:
					if id == 8 {
						wantSecond = true
					}
					if !receiver {
						wantFailed = true
					} else if id == 4 {
						wantRemember = append(wantRemember, ifaceB)
					} else {
						wantRemember = append(wantRemember, ifaceA)
					}
				}
				if wantFailed {
					break
				}
			}
		}
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			r.filterParamList(fields)
			return
		}()
		if failed != wantFailed {
			t.Fatalf("panic=%v want %v", failed, wantFailed)
		}
		if fields != nil {
			if len(fields.List) != length || cap(fields.List) != len(backing) || fields.Opening != 12 || fields.Closing != 13 ||
				len(backing) > 0 && &fields.List[:cap(fields.List)][0] != &backing[0] ||
				!slices.Equal(original, backing) {
				t.Fatal("outer field list changed")
			}
			for i, field := range backing {
				if field != nil && (field.Type != types[ids[i]] || !slices.Equal(field.Names, names)) {
					t.Fatal("outer field changed")
				}
			}
		}
		checkStruct := func(typ *ast.StructType, visible *ast.Field, changed bool) {
			if typ.Incomplete != changed {
				t.Fatal("struct Incomplete differs")
			}
			if changed {
				if len(typ.Fields.List) != 1 || typ.Fields.List[0] != visible {
					t.Fatal("struct kept fields differ")
				}
			} else if len(typ.Fields.List) != 2 || typ.Fields.List[1] != visible {
				t.Fatal("untouched struct changed")
			}
		}
		checkStruct(first, firstVisible, wantFirst)
		checkStruct(second, secondVisible, wantSecond)
		if ifaceA.Incomplete || ifaceB.Incomplete || len(ifaceA.Methods.List) != 1 || len(ifaceB.Methods.List) != 1 {
			t.Fatal("predeclared interface member changed")
		}
		var gotRemember []*ast.InterfaceType
		if r != nil {
			gotRemember = r.fixmap["int"]
			if len(r.types) != 1 || r.types["sentinel"] != sentinel || !slices.Equal(wantRemember, gotRemember) {
				t.Fatal("reader type map or remembered identities differ")
			}
			if fixmap != nil && !slices.Equal(fixmap["int"], gotRemember) {
				t.Fatal("existing fixmap was replaced")
			}
		}
		state := "ok"
		if failed {
			state = "panic"
		}
		remembered := make([]string, len(gotRemember))
		for i, iface := range gotRemember {
			if iface == ifaceA {
				remembered[i] = strconv.Itoa(3)
			} else {
				remembered[i] = strconv.Itoa(4)
			}
		}
		fmt.Fprintf(w, "~%s:%d:%d:%s\n", state, bit(first.Incomplete), bit(second.Incomplete), strings.Join(remembered, ","))
	}
	run(false, false, false, 0)
	run(true, false, true, 0, 3, -1)
	run(false, true, false, 0, -1)
	run(false, true, false, 3, 1, 7, 0)
	run(false, true, false, 3, 1, 3, 2)
	run(false, true, false, 2, 8, 1)
	run(true, true, false, 6, 3, 4, 3, 8, 4, 7)
	run(true, true, true, 4, 4, 1, -1, 2)
	run(true, true, true, 4, 3, 1, 5, 4)
	run(false, true, false, 1, 5, 2)
	run(true, true, false, 4, 0, 6, 2, 7)
	run(true, true, true, 3, 2, 2, 7, 4, 3)
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			ids := make([]int, rng.IntN(10))
			for i := range ids {
				ids[i] = rng.IntN(10) - 1
			}
			receiver := rng.IntN(3) != 0
			run(receiver, rng.IntN(8) != 0, receiver && rng.IntN(3) == 0, rng.IntN(len(ids)+1), ids...)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
