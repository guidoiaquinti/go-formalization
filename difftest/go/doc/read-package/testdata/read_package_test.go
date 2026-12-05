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

func readPackageWire(text string) string {
	fields := make([]string, len(text))
	for i := range len(text) {
		fields[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(fields, ",")
}

func TestGoLeanReadPackage(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_READ_PACKAGE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	group := func(text string) *ast.CommentGroup {
		return &ast.CommentGroup{List: []*ast.Comment{{Text: text}}}
	}
	names := []string{"z.go", "a.go", "middle.go", "α.go"}
	paths := []string{`"one.test/pkg"`, `"two.test/pkg"`, `"local/test"`, `"local/test"`, `""`, "bad literal"}
	aliases := []string{"", "", ".", "stable", "empty", ""}
	emit := func(all, preserve, old int, ids, codes []int) {
		t.Helper()
		var mode Mode
		if all != 0 {
			mode |= AllDecls
		}
		if preserve != 0 {
			mode |= PreserveAST
		}
		r := &reader{mode: AllMethods, filenames: []string{"old"}, imports: map[string]int{"old": 9},
			importByName: map[string]string{"stale": "old"},
			types:        map[string]*namedType{"Old": {}}, funcs: methodSet{"Old": {}},
			notes: map[string][]*Note{"OLD": {{}}}, order: 7}
		r.values = []*Value{{order: 6}}
		if old != 0 {
			r.doc, r.hasDotImp = "old", true
		}
		pkg := &ast.Package{Files: make(map[string]*ast.File)}
		sourceFunctions := make(map[int]*ast.FuncDecl)
		for position, id := range ids {
			code := codes[position]
			s := &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: paths[code]}}
			if alias := aliases[code]; alias != "" {
				s.Name = ast.NewIdent(alias)
			}
			value := &ast.GenDecl{Tok: token.VAR, TokPos: token.Pos(100 + id),
				Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("Exported")}}}}
			typeDecl := &ast.GenDecl{Tok: token.TYPE, TokPos: token.Pos(200 + id),
				Specs: []ast.Spec{&ast.TypeSpec{Name: ast.NewIdent(fmt.Sprintf("T%d", id)), Type: ast.NewIdent("int")}}}
			src := &ast.File{Doc: group(fmt.Sprintf("// file %d", id)),
				Comments: []*ast.CommentGroup{group(fmt.Sprintf("// BUG(owner): note %d", id))},
				Decls:    []ast.Decl{&ast.GenDecl{Tok: token.IMPORT, Specs: []ast.Spec{s}}, value, typeDecl}}
			for i, lead := range []string{"Func", "func"} {
				n := 2*id + i
				f := &ast.FuncDecl{Name: &ast.Ident{Name: fmt.Sprintf("%s%d", lead, n), NamePos: token.Pos(300 + n)},
					Type: &ast.FuncType{}, Body: &ast.BlockStmt{}, Doc: group("// function doc")}
				sourceFunctions[n] = f
				src.Decls = append(src.Decls, f)
			}
			pkg.Files[names[id]] = src
		}
		r.readPackage(pkg, mode)
		if r.mode != mode || r.filenames == nil || len(r.values) != len(ids)+1 ||
			r.values[0].order != 6 || r.order != 7+len(ids) ||
			r.types["Old"] != nil || r.funcs["Old"] != nil || r.notes["OLD"] != nil ||
			len(r.notes["BUG"]) != len(ids) {
			t.Fatal("package reset or state threading failed")
		}
		var filenames, values, types, functions, imports, bindings []string
		for i, filename := range r.filenames {
			filenames = append(filenames, readPackageWire(filename))
			id := slices.Index(names, filename)
			if id < 0 || r.notes["BUG"][i].Body != fmt.Sprintf("note %d\n", id) {
				t.Fatalf("notes did not follow filename order: file=%q note=%q", filename, r.notes["BUG"][i].Body)
			}
			src := pkg.Files[filename]
			wantDeclCount := 4 + all
			if (src.Doc != nil) != (preserve != 0) || (src.Comments != nil) != (preserve != 0) ||
				len(src.Decls) != wantDeclCount {
				t.Fatal("unexpected AST preservation or export filtering")
			}
		}
		for i, value := range r.values[1:] {
			if value.order != 7+i {
				t.Fatal("unexpected value order")
			}
			values = append(values, strconv.Itoa(int(value.Decl.TokPos)-100))
		}
		for _, typ := range r.types {
			types = append(types, strconv.Itoa(int(typ.decl.TokPos)-200))
		}
		for _, f := range r.funcs {
			n := int(f.Decl.Name.Pos()) - 300
			if f.Decl != sourceFunctions[n] || f.Doc != "function doc\n" ||
				(f.Decl.Body != nil) != (preserve != 0) || (f.Decl.Doc != nil) != (preserve != 0) {
				t.Fatal("unexpected function dispatch or AST preservation")
			}
			functions = append(functions, strconv.Itoa(n))
		}
		for path, count := range r.imports {
			imports = append(imports, fmt.Sprintf("%s=%d", readPackageWire(path), count))
		}
		for name, path := range r.importByName {
			bindings = append(bindings, readPackageWire(name)+"="+readPackageWire(path))
		}
		for _, entries := range [][]string{types, functions, imports, bindings} {
			slices.Sort(entries)
		}
		fmt.Fprintf(out, "%d %d %d %d", all, preserve, old, strconv.IntSize)
		for i, id := range ids {
			fmt.Fprintf(out, " %d %d", id, codes[i])
		}
		fmt.Fprintf(out, "~%s|%s|%t|%s|%s|%s|%s|%s\n", strings.Join(filenames, ";"),
			readPackageWire(r.doc), r.hasDotImp, strings.Join(imports, ";"), strings.Join(bindings, ";"),
			strings.Join(values, ","), strings.Join(types, ";"), strings.Join(functions, ";"))
	}
	for flags := range 8 {
		emit(flags&1, flags>>1&1, flags>>2&1, []int{0, 3, 2, 1}, []int{0, 2, 4, 1})
	}
	emit(0, 0, 0, nil, nil)
	emit(1, 1, 1, nil, nil)
	emit(0, 0, 0, []int{2, 0}, []int{3, 3})
	emit(0, 1, 1, []int{3}, []int{5})
	emit(1, 0, 0, []int{3, 2}, []int{5, 3})
	emit(1, 1, 0, []int{1, 2}, []int{0, 0})
	for _, seed := range []uint64{17, 2718, 65537} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			ids := random.Perm(4)[:random.IntN(5)]
			codes := make([]int, len(ids))
			for i := range codes {
				codes[i] = random.IntN(len(paths))
			}
			emit(random.IntN(2), random.IntN(2), random.IntN(2), ids, codes)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
