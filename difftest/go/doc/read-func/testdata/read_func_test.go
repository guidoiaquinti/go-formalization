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

func readFuncPanicked(action func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	action()
	return false
}

func TestGoLeanReadFunc(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_READ_FUNC_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	expr := func(code int) ast.Expr {
		switch code {
		case 0, 5:
			return ast.NewIdent("T")
		case 1:
			return &ast.StarExpr{X: ast.NewIdent("U")}
		case 2:
			return &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent("T")}
		case 3:
			return ast.NewIdent("int")
		case 4:
			return ast.NewIdent("private")
		case 6:
			return ast.NewIdent("_")
		case 7:
			return &ast.ArrayType{Elt: ast.NewIdent("T")}
		case 8:
			return &ast.ArrayType{Len: &ast.BasicLit{Value: "3"}, Elt: &ast.StarExpr{X: ast.NewIdent("U")}}
		case 9:
			return &ast.IndexExpr{X: ast.NewIdent("T"), Index: ast.NewIdent("V")}
		case 10:
			return &ast.ParenExpr{X: ast.NewIdent("U")}
		default:
			return &ast.MapType{}
		}
	}
	emit := func(storage, inputOK, receiver, preserve, all, typeOK, param, seedType, prior int, results ...int) {
		t.Helper()
		var r *reader
		var f *ast.FuncDecl
		newProjection := func(name string) *namedType {
			return &namedType{name: name, funcs: make(methodSet), methods: make(methodSet)}
		}
		existing := &Func{Name: "F", Doc: "already documented"}
		if storage != 0 {
			r = &reader{funcs: make(methodSet)}
			if preserve == 1 {
				r.mode |= PreserveAST
			}
			if all == 1 {
				r.mode |= AllDecls
			}
			if prior == 1 {
				r.funcs["F"] = existing
			}
			if prior == 2 {
				r.funcs = nil
			}
			if storage == 2 {
				r.types = make(map[string]*namedType)
				switch seedType {
				case 1:
					r.types["T"] = newProjection("T")
				case 2:
					r.types["T"] = nil
				case 3:
					r.types["int"] = newProjection("int")
				}
			}
		}

		if inputOK == 1 {
			f = &ast.FuncDecl{
				Name: ast.NewIdent("F"),
				Body: &ast.BlockStmt{},
				Doc:  &ast.CommentGroup{List: []*ast.Comment{{Text: "// new"}}},
			}
			switch receiver {
			case -3:
			case -2:
				f.Recv = &ast.FieldList{}
			case -1:
				f.Recv = &ast.FieldList{List: []*ast.Field{nil}}
			default:
				f.Recv = &ast.FieldList{List: []*ast.Field{{Type: expr(receiver)}}}
			}
			if typeOK == 1 {
				f.Type = &ast.FuncType{}
				switch param {
				case 1:
					f.Type.TypeParams = &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("T")}}}}
				case 2:
					f.Type.TypeParams = &ast.FieldList{List: []*ast.Field{{Names: []*ast.Ident{ast.NewIdent("U")}}}}
				case 3:
					f.Type.TypeParams = &ast.FieldList{List: []*ast.Field{nil}}
				}
				if len(results) != 0 {
					f.Type.Results = &ast.FieldList{}
				}
				for _, code := range results {
					var field *ast.Field
					if code != -1 {
						field = &ast.Field{Type: expr(code)}
						if code == 5 {
							field.Names = []*ast.Ident{ast.NewIdent("first"), ast.NewIdent("second")}
						}
					}
					f.Type.Results.List = append(f.Type.Results.List, field)
				}
			}
		}

		panicked := readFuncPanicked(func() { r.readFunc(f) })
		target := "-"
		verify := func(c *Func, by string) {
			if c == nil || c == existing {
				return
			}
			if target != "-" || c.Decl != f || c.Name != "F" || c.Doc != "new\n" {
				t.Fatalf("unexpected registration %s: %+v", by, c)
			}
			target = by
		}
		created := make([]string, 4)
		if r != nil {
			verify(r.funcs["F"], "ordinary")
		}
		for i, name := range []string{"T", "U", "int", "private"} {
			var entry *namedType
			if r != nil {
				entry = r.types[name]
			}
			preset := (name == "T" && seedType == 1) || (name == "int" && seedType == 3)
			created[i] = strconv.FormatBool(entry != nil && !preset)
			if entry != nil {
				if entry.name != name {
					t.Fatal("lookup installed a differently named type")
				}
				verify(entry.funcs["F"], "factory:"+name)
				verify(entry.methods["F"], "method:"+name)
			}
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d", storage, inputOK, receiver,
			preserve, all, typeOK, param, seedType, prior)
		for _, code := range results {
			fmt.Fprintf(out, " %d", code)
		}
		fmt.Fprintf(out, "~%t:%t:%t:%s@%s\n", panicked, f != nil && f.Body == nil,
			f != nil && f.Doc == nil, target, strings.Join(created, ","))
	}
	emit(0, 1, -3, 0, 0, 1, 0, 0, 0, 0)
	emit(2, 0, -3, 0, 0, 1, 0, 0, 0, 0)
	emit(2, 1, 1, 0, 0, 0, 0, 0, 0)
	emit(2, 1, -2, 0, 0, 1, 0, 0, 0)
	emit(2, 1, -1, 0, 0, 1, 0, 0, 0)
	emit(2, 1, 2, 1, 0, 1, 0, 0, 0)
	emit(2, 1, 0, 0, 0, 1, 0, 2, 0)
	emit(2, 1, -3, 1, 0, 1, 0, 0, 0, 3, 8)
	emit(2, 1, -3, 0, 0, 1, 0, 0, 0, 0, 0, 1)
	emit(2, 1, -3, 0, 0, 1, 0, 0, 0, 5)
	emit(2, 1, -3, 0, 0, 1, 1, 0, 0, 0, 1)
	emit(2, 1, -3, 0, 1, 1, 0, 3, 0, 3)
	emit(2, 1, -3, 0, 0, 1, 0, 0, 1, 4)
	emit(2, 1, -3, 0, 0, 1, 0, 0, 2, 0, 1)
	emit(1, 1, -3, 0, 0, 1, 0, 0, 0, 0)
	emit(2, 1, -3, 0, 0, 1, 3, 0, 0, 2, 0)
	emit(2, 1, -3, 0, 0, 1, 0, 0, 0, 0, 1, -1)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			results := make([]int, rng.IntN(7))
			for i := range results {
				results[i] = rng.IntN(13) - 1
			}
			storage, receiver := 2, -3
			if rng.IntN(10) == 0 {
				storage = rng.IntN(2)
			}
			if rng.IntN(3) == 0 {
				receiver = rng.IntN(15) - 3
			}
			emit(storage, min(1, rng.IntN(20)), receiver, rng.IntN(2), rng.IntN(2),
				min(1, rng.IntN(10)), rng.IntN(4), rng.IntN(4), rng.IntN(3), results...)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
