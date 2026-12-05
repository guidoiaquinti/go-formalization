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

type exportProfile struct {
	nonnil  bool
	length  int
	choices []int
}

func exportDecl(kind int) ast.Decl {
	switch kind {
	case 0:
		return &ast.FuncDecl{Name: ast.NewIdent("private")}
	case 1:
		return &ast.FuncDecl{Name: ast.NewIdent("Ω")}
	case 2:
		return &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{
			&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("private")}},
		}}
	case 3:
		return &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{
			&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("private"), ast.NewIdent("Public")}},
		}}
	case 4:
		return &ast.GenDecl{Tok: token.TYPE, Specs: []ast.Spec{
			&ast.TypeSpec{Name: ast.NewIdent("Public"), Type: ast.NewIdent("int")},
		}}
	case 5:
		return &ast.FuncDecl{}
	default:
		return &ast.BadDecl{}
	}
}

func exportResult(r *reader, src *ast.File) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	r.fileExports(src)
	return false
}

func TestGoLeanFileExports(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_FILE_EXPORTS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(f)
	emit := func(p exportProfile) {
		var backing []ast.Decl
		if p.nonnil {
			backing = make([]ast.Decl, len(p.choices))
		}
		indexes := make(map[ast.Decl]int, len(backing))
		flag := 0
		if p.nonnil {
			flag = 1
		}
		fmt.Fprintf(out, "%d %d", flag, p.length)
		for i, kind := range p.choices {
			decl := exportDecl(kind)
			backing[i] = decl
			indexes[decl] = i + 1
			fmt.Fprintf(out, " %d", kind)
		}
		before := &ast.CommentGroup{List: []*ast.Comment{{Text: "// marker"}}}
		src := &ast.File{Decls: backing[:p.length], Doc: before}
		r := reader{types: make(map[string]*namedType)}
		failed := exportResult(&r, src)
		var accepted []int
		wantPanic := false
		for i, kind := range p.choices[:p.length] {
			if kind == 5 {
				wantPanic = true
				break
			}
			if kind == 1 || kind == 3 || kind == 4 {
				accepted = append(accepted, i+1)
			}
		}
		wantLength := len(accepted)
		if wantPanic {
			wantLength = p.length
		}
		wantSlots := slices.Clone(accepted)
		for i := len(accepted); i < len(backing); i++ {
			wantSlots = append(wantSlots, i+1)
		}
		gotSlots := make([]int, len(backing))
		for i, decl := range backing {
			gotSlots[i] = indexes[decl]
		}
		if failed != wantPanic || len(src.Decls) != wantLength || !slices.Equal(gotSlots, wantSlots) {
			t.Fatalf("profile %+v: got (%t, %d, %v), want (%t, %d, %v)",
				p, failed, len(src.Decls), gotSlots, wantPanic, wantLength, wantSlots)
		}
		if src.Doc != before || cap(src.Decls) != cap(backing) || (src.Decls == nil) != (backing == nil) {
			t.Fatalf("changed file metadata, slice capacity or nilness for %+v", p)
		}
		result := "ok"
		if failed {
			result = "panic"
		}
		payload := "nil"
		if backing != nil {
			slots := make([]string, len(backing))
			for i, id := range gotSlots {
				slots[i] = strconv.Itoa(id)
			}
			payload = strings.Join(slots, ",")
		}
		fmt.Fprintf(out, "~%s:%d:%s\n", result, len(src.Decls), payload)
	}
	fixed := []exportProfile{
		{}, {true, 0, nil}, {true, 0, []int{1, 5}}, {true, 1, []int{0}},
		{true, 1, []int{1}}, {true, 1, []int{5}}, {true, 1, []int{6}},
		{true, 4, []int{0, 3, 5, 1}}, {true, 5, []int{4, 2, 1, 3, 6}},
		{true, 3, []int{0, 2, 6, 1, 5}}, {true, 2, []int{3, 4, 0}},
		{true, 3, []int{5, 0, 3}},
	}
	for _, p := range fixed {
		emit(p)
	}
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			cells := make([]int, rng.IntN(21))
			length := rng.IntN(len(cells) + 1)
			for i := range cells {
				cells[i] = rng.IntN(7)
			}
			emit(exportProfile{true, length, cells})
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
