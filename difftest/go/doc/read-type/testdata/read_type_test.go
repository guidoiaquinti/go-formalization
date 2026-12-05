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

func readTypePanicked(action func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	action()
	return false
}

func readTypeDocWire(doc string) string {
	raw := make([]string, len(doc))
	for i := range len(doc) {
		raw[i] = strconv.Itoa(int(doc[i]))
	}
	return strings.Join(raw, ",")
}

func TestGoLeanReadType(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_READ_TYPE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	group := func(text string) *ast.CommentGroup {
		return &ast.CommentGroup{List: []*ast.Comment{{Text: text}}}
	}
	broken := func() *ast.CommentGroup { return &ast.CommentGroup{List: []*ast.Comment{nil}} }
	declFor := func(code int) *ast.GenDecl {
		switch code {
		case 1:
			return &ast.GenDecl{}
		case 2:
			return &ast.GenDecl{Doc: group("// D")}
		case 3:
			return &ast.GenDecl{Doc: broken()}
		default:
			return nil
		}
	}
	fieldFor := func(code int) *ast.Field {
		switch code {
		case -1:
			return nil
		case 0:
			return &ast.Field{Names: []*ast.Ident{ast.NewIdent("named")}, Type: ast.NewIdent("U")}
		case 1:
			return &ast.Field{Type: ast.NewIdent("T")}
		case 2:
			return &ast.Field{Type: &ast.StarExpr{X: ast.NewIdent("T")}}
		case 3:
			return &ast.Field{Type: &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent("U")}}
		case 4:
			return &ast.Field{Type: &ast.ParenExpr{X: &ast.StarExpr{X: ast.NewIdent("U")}}}
		case 5:
			return &ast.Field{Type: ast.NewIdent("Parent")}
		case 7:
			return &ast.Field{Type: ast.NewIdent("U")}
		default:
			return &ast.Field{Type: &ast.ArrayType{Elt: ast.NewIdent("U")}}
		}
	}
	emit := func(storage, entry, edgeMap, nameTag, preserve, declTag, specTag, kind, childTag int, codes ...int) {
		t.Helper()
		var r *reader
		var named *ast.Ident
		switch nameTag {
		case 0:
			named = ast.NewIdent("Parent")
		case 1:
			named = ast.NewIdent("_")
		case 2:
			named = ast.NewIdent("")
		}
		if storage != 0 {
			r = &reader{}
			if preserve != 0 {
				r.mode = PreserveAST
			}
			if storage == 2 {
				r.types = make(map[string]*namedType)
			}
		}

		old := &ast.GenDecl{}
		if storage == 2 {
			if named != nil && entry != 0 {
				r.types[named.Name] = nil
				if entry == 2 {
					parent := &namedType{name: named.Name, decl: old, doc: "old", isStruct: true}
					if edgeMap != 0 {
						parent.embedded = make(embeddedSet)
					}
					r.types[named.Name] = parent
				}
			}
			switch childTag {
			case 1:
				r.types["T"] = nil
			case 2:
				r.types["T"] = &namedType{name: "T"}
			}
		}

		var members ast.FieldList
		for _, code := range codes {
			members.List = append(members.List, fieldFor(code))
		}
		var expr ast.Expr
		switch kind {
		case 1:
			expr = &ast.StructType{Fields: &members}
		case 2:
			expr = &ast.InterfaceType{Methods: &members}
		case 3:
			expr = (*ast.StructType)(nil)
		case 4:
			expr = (*ast.InterfaceType)(nil)
		default:
			expr = ast.NewIdent("int")
		}
		var spec *ast.TypeSpec
		if nameTag != -2 {
			spec = &ast.TypeSpec{Name: named, Type: expr}
			switch specTag {
			case 1:
				spec.Doc = group("// S")
			case 2:
				spec.Doc = broken()
			case 3:
				spec.Doc = &ast.CommentGroup{}
			}
		}
		decl := declFor(declTag)
		var parent *namedType
		if storage == 2 && named != nil {
			parent = r.types[named.Name]
		}
		previous := parent
		panicked := readTypePanicked(func() { r.readType(decl, spec) })
		if storage == 2 && named != nil {
			parent = r.types[named.Name]
		}
		if previous != nil && previous != parent {
			t.Fatal("readType replaced previously stored namedType pointer")
		}
		if parent != nil && (parent.name != named.Name ||
			(previous == nil && (parent.embedded == nil || parent.funcs == nil || parent.methods == nil))) {
			t.Fatal("readType inserted an incorrectly initialized namedType")
		}
		associated, text, isStruct := "old", "", false
		if parent != nil {
			text, isStruct = parent.doc, parent.isStruct
			if parent.decl != old {
				if parent.decl != decl {
					t.Fatal("readType installed an unexpected declaration pointer")
				}
				associated = strconv.FormatBool(decl != nil)
			}
		}
		inserted, marked, edges := make([]string, 3), make([]string, 3), make([]string, 3)
		names := []string{"Parent", "T", "U"}
		for i, name := range names {
			var entry *namedType
			if storage == 2 {
				entry = r.types[name]
			}
			newChild := entry != nil && entry != parent && !(name == "T" && childTag == 2)
			inserted[i] = strconv.FormatBool(newChild)
			marked[i] = strconv.FormatBool(entry != nil && entry.isEmbedded)
			edges[i] = "-"
			if parent != nil && entry != nil {
				if pointer, found := parent.embedded[entry]; found {
					edges[i] = strconv.FormatBool(pointer)
				}
			}
		}

		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d", storage, entry, edgeMap, nameTag, preserve,
			declTag, specTag, kind, childTag)
		for _, code := range codes {
			fmt.Fprintf(out, " %d", code)
		}
		fmt.Fprintf(out, "~%t:%t:%s:%t:%t:%s:%t@%s@%s@%s\n", panicked, parent != nil && previous == nil,
			associated, specTag != 0 && spec != nil && spec.Doc == nil, declTag > 1 && decl.Doc == nil,
			readTypeDocWire(text), isStruct, strings.Join(inserted, ","), strings.Join(marked, ","), strings.Join(edges, ","))
	}
	emit(0, 0, 0, 1, 0, 0, 1, 1, 0, 1)
	emit(0, 0, 0, 0, 0, 2, 1, 1, 0)
	emit(1, 0, 0, 0, 0, 2, 1, 1, 0)
	emit(2, 1, 0, 0, 0, 2, 1, 1, 0, 1)
	emit(2, 2, 1, 0, 0, 3, 1, 1, 0, 2, 1, 5, 0, 3, 4)
	emit(2, 2, 1, 0, 1, 2, 0, 2, 2, 2, 7)
	emit(2, 2, 1, 0, 0, 2, 3, 2, 0, 1)
	emit(2, 2, 0, 0, 0, 2, 2, 1, 0, 1)
	emit(2, 2, 0, 0, 0, 2, 1, 1, 0, 1, 7)
	emit(2, 0, 0, 0, 0, 2, 1, 1, 0, 2, -1, 7)
	emit(2, 0, 0, 0, 0, 2, 1, 3, 2)
	emit(2, 0, 0, 0, 1, 0, 1, 0, 0)
	emit(2, 2, 1, 0, 0, 0, 1, 0, 0)
	emit(2, 0, 0, 0, 0, 0, 0, 0, 0)
	emit(2, 0, 0, -2, 0, 2, 0, 0, 0)
	emit(2, 2, 1, 0, 0, 1, 1, 1, 1, 2, 7)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			codes := make([]int, rng.IntN(7))
			for i := range codes {
				codes[i] = rng.IntN(9) - 1
			}
			storage := 2
			if rng.IntN(8) == 0 {
				storage = rng.IntN(2)
			}
			name := 0
			if rng.IntN(8) == 0 {
				name = rng.IntN(5) - 2
			}
			emit(storage, rng.IntN(3), rng.IntN(2), name, rng.IntN(2),
				rng.IntN(4), rng.IntN(4), rng.IntN(5), rng.IntN(3), codes...)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
