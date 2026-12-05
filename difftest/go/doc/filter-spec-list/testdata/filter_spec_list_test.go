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

type leanSpecListCell struct {
	kind, typ int
	rhs       bool
	names     []int
}

type leanSpecTypeView struct {
	kind     int
	pos, end token.Pos
	copied   bool
}

func TestGoLeanFilterSpecList(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_FILTER_SPEC_LIST_ROWS"))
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
	identNames := []string{"hidden", "Exported", "Ω", "\xff"}
	describe := func(value ast.Expr, copied bool) leanSpecTypeView {
		switch x := value.(type) {
		case nil:
			return leanSpecTypeView{}
		case *ast.Ident:
			if x == nil {
				return leanSpecTypeView{kind: 4}
			}
			if x.Name != "T" || copied && x.Obj != nil {
				t.Fatal("identifier copy changed name or object projection")
			}
			return leanSpecTypeView{kind: 1, pos: x.NamePos, copied: copied}
		case *ast.SelectorExpr:
			if x == nil {
				return leanSpecTypeView{kind: 5}
			}
			qual, ok := x.X.(*ast.Ident)
			if !ok {
				return leanSpecTypeView{kind: 6}
			}
			if x.Sel == nil {
				return leanSpecTypeView{kind: 7}
			}
			if qual.Name != "pkg" || x.Sel.Name != "T" || copied && (qual.Obj != nil || x.Sel.Obj != nil) {
				t.Fatal("selector copy changed names or object projection")
			}
			return leanSpecTypeView{kind: 2, pos: qual.NamePos, end: x.Sel.NamePos, copied: copied}
		default:
			return leanSpecTypeView{kind: 3}
		}
	}
	run := func(constant, nonnil bool, length int, cells ...leanSpecListCell) {
		fmt.Fprintf(w, "%d %d %d", bit(constant), bit(nonnil), length)
		var backing []ast.Spec
		if nonnil {
			backing = make([]ast.Spec, len(cells))
		}
		types := make([]ast.Expr, len(cells))
		expected := make([]leanSpecTypeView, len(cells))
		identities := map[ast.Spec]int{nil: 0, (*ast.ValueSpec)(nil): 100}
		for i, cell := range cells {
			id := i + 1
			fmt.Fprintf(w, " -9 %d %d %d", cell.kind, cell.typ, bit(cell.rhs))
			for _, name := range cell.names {
				fmt.Fprintf(w, " %d", name)
			}
			switch cell.kind {
			case 1:
				spec := &ast.ImportSpec{}
				identities[spec] = id
				backing[i] = spec
			case 2:
			case 3:
				backing[i] = (*ast.ValueSpec)(nil)
			default:
				spec := &ast.ValueSpec{}
				for _, name := range cell.names {
					if name < 0 {
						spec.Names = append(spec.Names, nil)
					} else {
						spec.Names = append(spec.Names, &ast.Ident{Name: identNames[name], NamePos: token.Pos(100 + id)})
					}
				}
				if cell.rhs {
					spec.Values = []ast.Expr{&ast.BasicLit{Value: "1"}}
				}
				typ := &ast.Ident{Name: "T", NamePos: token.Pos(300 + id), Obj: &ast.Object{}}
				qual := &ast.Ident{Name: "pkg", NamePos: token.Pos(300 + id), Obj: &ast.Object{}}
				selected := &ast.Ident{Name: "T", NamePos: token.Pos(400 + id), Obj: &ast.Object{}}
				switch cell.typ {
				case 1:
					spec.Type = typ
				case 2:
					spec.Type = &ast.SelectorExpr{X: qual, Sel: selected}
				case 3:
					spec.Type = &ast.ParenExpr{X: typ}
				case 4:
					spec.Type = (*ast.Ident)(nil)
				case 5:
					spec.Type = (*ast.SelectorExpr)(nil)
				case 6:
					spec.Type = &ast.SelectorExpr{X: &ast.ParenExpr{X: typ}, Sel: selected}
				case 7:
					spec.Type = &ast.SelectorExpr{X: qual}
				}
				identities[spec] = id
				backing[i] = spec
				types[i] = spec.Type
				expected[i] = describe(spec.Type, false)
			}
		}
		original := slices.Clone(backing)
		wantBacking := slices.Clone(backing)
		wantPanic := false
		if constant {
			previous := leanSpecTypeView{}
			for i, cell := range cells[:length] {
				if cell.kind != 0 {
					wantPanic = true
					break
				}
				if expected[i].kind == 0 && !cell.rhs && previous.kind != 0 {
					if len(cell.names) == 0 || cell.names[0] < 0 || previous.kind == 4 || previous.kind == 5 || previous.kind == 7 {
						wantPanic = true
						break
					}
					switch previous.kind {
					case 1, 2:
						expected[i] = leanSpecTypeView{kind: previous.kind, pos: token.Pos(101 + i), copied: true}
					}
				}
				exported := false
				for _, name := range cell.names {
					if name < 0 {
						wantPanic = true
						break
					}
					if name == 1 || name == 2 {
						exported = true
						break
					}
				}
				if wantPanic {
					break
				}
				if exported {
					previous = leanSpecTypeView{}
				} else {
					previous = expected[i]
				}
			}
		}
		kept := 0
		if !wantPanic {
			for i, cell := range cells[:length] {
				keep := cell.kind == 1
				if cell.kind == 3 {
					wantPanic = true
					break
				}
				if cell.kind == 0 {
					for _, name := range cell.names {
						if name < 0 {
							wantPanic = true
							break
						}
						if name == 1 || name == 2 {
							keep = true
						}
					}
				}
				if wantPanic {
					break
				}
				if keep {
					wantBacking[kept] = original[i]
					kept++
				}
			}
		}
		var out []ast.Spec
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			var r *reader
			tok := token.VAR
			if constant {
				tok = token.CONST
			}
			out = r.filterSpecList(backing[:length], tok)
			return
		}()
		if failed != wantPanic {
			t.Fatalf("panic=%v want %v", failed, wantPanic)
		}
		if !slices.Equal(backing, wantBacking) {
			t.Fatal("backing order or identity differs")
		}
		if !failed && (len(out) != kept || cap(out) != cap(backing) || (out == nil) != (backing == nil) ||
			cap(out) > 0 && &out[:cap(out)][0] != &backing[0]) {
			t.Fatal("output slice header differs")
		}
		status := "ok"
		size := len(out)
		if failed {
			status = "panic"
			size = length
		}
		fmt.Fprintf(w, "~%s:%d:", status, size)
		if backing == nil {
			fmt.Fprint(w, "nil")
		} else {
			for i, entry := range backing {
				if i > 0 {
					fmt.Fprint(w, ",")
				}
				fmt.Fprint(w, identities[entry])
			}
		}
		fmt.Fprint(w, "@")
		var prepared []string
		for i, entry := range original[:length] {
			spec, ok := entry.(*ast.ValueSpec)
			if !ok || spec == nil {
				prepared = append(prepared, "-")
				continue
			}
			model := describe(spec.Type, spec.Type != types[i])
			if model != expected[i] {
				t.Fatalf("type projection got %+v want %+v", model, expected[i])
			}
			parts := []string{strconv.Itoa(model.kind)}
			if model.kind == 1 || model.kind == 2 {
				parts = append(parts, strconv.Itoa(int(model.pos)))
			}
			if model.kind == 2 {
				parts = append(parts, strconv.Itoa(int(model.end)))
			}
			if model.copied {
				parts = append(parts, "copy")
			} else {
				parts = append(parts, "old")
			}
			prepared = append(prepared, strings.Join(parts, ","))
		}
		fmt.Fprintln(w, strings.Join(prepared, "|"))
	}
	val := func(typ int, rhs bool, names ...int) leanSpecListCell {
		return leanSpecListCell{typ: typ, rhs: rhs, names: names}
	}
	run(false, false, 0)
	run(true, true, 0, val(1, false, 0))
	run(true, true, 3, val(1, false, 0), val(0, false, 1), val(0, false, 2))
	run(true, true, 3, val(2, false, 0), val(0, false, 0), val(0, false, 2))
	run(true, true, 3, val(2, false, 0), val(0, true, 0), val(0, false, 1))
	run(true, true, 2, val(3, false, 0), val(0, false, 1))
	run(true, true, 2, val(7, false, 0), val(0, false, 1))
	run(true, true, 3, val(1, false, 0), val(0, false, 0, -1), val(0, false, 1))
	run(true, true, 3, val(1, false, 0), val(0, false, 1), leanSpecListCell{kind: 1})
	run(false, true, 4, val(1, false, 0), val(0, false, 1), leanSpecListCell{kind: 3}, val(0, false, 1))
	run(false, true, 3, leanSpecListCell{kind: 1}, leanSpecListCell{kind: 2}, val(0, false, 2))
	run(true, true, 2, val(1, false, 0), val(0, false))
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			cells := make([]leanSpecListCell, rng.IntN(10))
			for i := range cells {
				kind := 0
				if rng.IntN(8) == 0 {
					kind = 1 + rng.IntN(3)
				}
				typ := 0
				if rng.IntN(3) == 0 {
					typ = rng.IntN(8)
				}
				names := make([]int, rng.IntN(5))
				for j := range names {
					names[j] = rng.IntN(5) - 1
				}
				cells[i] = leanSpecListCell{kind, typ, rng.IntN(3) == 0, names}
			}
			run(rng.IntN(2) == 0, true, rng.IntN(len(cells)+1), cells...)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
