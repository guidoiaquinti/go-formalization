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

func readFileWire(text string) string {
	fields := make([]string, len(text))
	for i := range len(text) {
		fields[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(fields, ",")
}

func TestGoLeanReadFile(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_READ_FILE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	group := func(text string) *ast.CommentGroup {
		return &ast.CommentGroup{List: []*ast.Comment{{Text: text}}}
	}
	paths := []string{`"os"`, `"one.test/pkg"`, `"two.test/pkg"`, `"example.test/go-tools/v2"`,
		`"example.test/\u03a9mega"`, "`odd-name`", `""`, "not quoted"}
	names := []string{"", "shared", ".", "_", "pkg"}
	emit := func(preserve, hasDoc, hasComments, old int, codes []int) {
		t.Helper()
		r := &reader{imports: make(map[string]int), importByName: make(map[string]string),
			types: make(map[string]*namedType), notes: make(map[string][]*Note)}
		if preserve != 0 {
			r.mode = PreserveAST
		}
		if old != 0 {
			r.doc, r.hasDotImp = "old", true
			r.imports["os"], r.importByName["pkg"] = 7, "prior.test/pkg"
		}
		src := &ast.File{}
		if hasDoc != 0 {
			src.Doc = group("// new")
		}
		if hasComments != 0 {
			src.Comments = []*ast.CommentGroup{group("// BUG(owner): a note")}
		}
		originals := make(map[int]*ast.GenDecl)
		allSpecs := make(map[token.Pos]*ast.TypeSpec)
		for index, code := range codes {
			id := index + 1
			d := &ast.GenDecl{TokPos: token.Pos(id * 100), Doc: group("// type or value")}
			spec := func(offset int) *ast.TypeSpec {
				pos := token.Pos(id*100 + offset)
				s := &ast.TypeSpec{Name: &ast.Ident{Name: fmt.Sprintf("T%d", pos), NamePos: pos},
					Type: ast.NewIdent("int")}
				allSpecs[pos] = s
				return s
			}
			switch code {
			case 0:
				src.Decls = append(src.Decls, &ast.FuncDecl{Name: ast.NewIdent("Ignored")})
				continue
			case 1, 2:
				d.Tok = token.VAR
				if code == 1 {
					d.Tok = token.CONST
				}
				d.Specs = []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("Value")}}}
			case 3, 4, 5, 6:
				d.Tok = token.TYPE
				switch code {
				case 3, 4:
					d.Specs = []ast.Spec{spec(10)}
					if code == 4 {
						d.Lparen = d.TokPos + 1
					}
				case 5:
					d.Lparen = d.TokPos + 1
					d.Specs = []ast.Spec{spec(10), &ast.ValueSpec{}, spec(12)}
				case 6:
					d.Specs = []ast.Spec{&ast.ValueSpec{}}
				}
			case 7:
				d.Tok = token.IMPORT
				d.Specs = []ast.Spec{&ast.ValueSpec{}}
			default:
				d.Tok = token.IMPORT
				index := code - 10
				s := &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: paths[index/5]}}
				if name := names[index%5]; name != "" {
					s.Name = ast.NewIdent(name)
				}
				d.Specs = []ast.Spec{&ast.ValueSpec{}, s}
			}
			originals[id] = d
			src.Decls = append(src.Decls, d)
		}
		r.readFile(src)
		if len(r.notes["BUG"]) != hasComments || len(r.funcs) != 0 {
			t.Fatal("expected note scan and no function handling")
		}
		var values, types, imports, aliases []string
		for i, value := range r.values {
			id := int(value.Decl.TokPos) / 100
			if value.Decl != originals[id] || value.Doc != "type or value\n" || value.order != i ||
				(value.Decl.Doc != nil) != (preserve != 0) {
				t.Fatal("unexpected value declaration projection")
			}
			values = append(values, strconv.Itoa(id))
		}
		for _, typ := range r.types {
			d := typ.decl
			if d == nil || d.Tok != token.TYPE || len(d.Specs) != 1 || typ.doc != "type or value\n" ||
				(d.Doc != nil) != (preserve != 0) {
				t.Fatal("unexpected type declaration projection")
			}
			spec := d.Specs[0].(*ast.TypeSpec)
			id := int(spec.Pos()) / 100
			synthetic := d != originals[id]
			if spec != allSpecs[spec.Pos()] || synthetic && (d.TokPos != spec.Pos() ||
				d.Lparen.IsValid() || (preserve == 0 && originals[id].Doc == nil) ||
				(preserve != 0 && d.Doc != originals[id].Doc)) {
				t.Fatal("unexpected synthetic type position, specification, or declaration documentation")
			}
			types = append(types, fmt.Sprintf("%d,%d,%t", id, spec.Pos(), synthetic))
		}
		for path, count := range r.imports {
			imports = append(imports, fmt.Sprintf("%s=%d", readFileWire(path), count))
		}
		for name, path := range r.importByName {
			aliases = append(aliases, readFileWire(name)+"="+readFileWire(path))
		}
		for _, entries := range [][]string{types, imports, aliases} {
			slices.Sort(entries)
		}
		fmt.Fprintf(out, "%d %d %d %d %d", preserve, hasDoc, hasComments, old, strconv.IntSize)
		for _, code := range codes {
			fmt.Fprintf(out, " %d", code)
		}
		fmt.Fprintf(out, "~%s|%t|%t|%t|%s|%s|%s|%s\n",
			readFileWire(r.doc), src.Doc != nil, src.Comments != nil, r.hasDotImp,
			strings.Join(imports, ";"), strings.Join(aliases, ";"), strings.Join(values, ","), strings.Join(types, ";"))
	}
	for flags := range 16 {
		emit(flags&1, flags>>1&1, flags>>2&1, flags>>3&1, []int{1, 2, 0, 3, 4, 5, 6, 7, 10, 15, 20, 32, 19, 24, 49})
	}
	emit(0, 0, 0, 0, nil)
	emit(1, 1, 1, 0, []int{26, 19, 24, 19, 10, 11})
	emit(0, 0, 1, 0, []int{41, 16, 21, 21})
	emit(0, 1, 0, 0, []int{45, 46, 47, 48, 49})
	emit(1, 1, 1, 1, []int{40, 42, 43, 44})
	for _, seed := range []uint64{17, 2718, 65537} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			codes := make([]int, random.IntN(15))
			for i := range codes {
				codes[i] = random.IntN(48)
				if codes[i] >= 8 {
					codes[i] += 2
				}
			}
			emit(random.IntN(2), random.IntN(2), random.IntN(2), random.IntN(2), codes)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
