package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func observeSortingName(decl *ast.GenDecl) (result string, panicked bool) {
	defer func() { panicked = recover() != nil }()
	result = sortingName(decl)
	return
}

func TestGoLeanSortingName(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_SORTING_NAME_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(shape, variant int, name string) {
		t.Helper()
		decl := &ast.GenDecl{Tok: []token.Token{token.CONST, token.VAR, token.TYPE, token.IMPORT, token.ILLEGAL}[variant]}
		want, panicExpected := "", false
		switch shape {
		case 0:
			decl = nil
			panicExpected = true
		case 1:
			if variant%2 == 0 {
				decl.Specs = []ast.Spec{}
			}
		case 2:
			decl.Specs = make([]ast.Spec, 2+variant)
			decl.Specs[0] = &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent(name)}}
			decl.Specs[1] = (*ast.ValueSpec)(nil)
		case 3:
			first := []ast.Spec{nil, &ast.TypeSpec{Name: ast.NewIdent(name)}, &ast.ImportSpec{},
				(*ast.TypeSpec)(nil), (*ast.ImportSpec)(nil)}[variant]
			decl.Specs = []ast.Spec{first}
		case 4:
			decl.Specs = []ast.Spec{(*ast.ValueSpec)(nil)}
			panicExpected = true
		case 5:
			spec := &ast.ValueSpec{Names: nil, Type: ast.NewIdent(name)}
			if variant%2 == 0 {
				spec.Names = []*ast.Ident{}
			}
			decl.Specs = []ast.Spec{spec}
			panicExpected = true
		case 6:
			decl.Specs = []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{nil, ast.NewIdent(name)}}}
			panicExpected = true
		case 7:
			names := []*ast.Ident{{Name: name, NamePos: 123, Obj: &ast.Object{Kind: ast.Var, Name: "Other"}}}
			if variant%2 == 0 {
				names = append(names, nil, ast.NewIdent("Later"))
			}
			decl.Specs = []ast.Spec{&ast.ValueSpec{Names: names, Type: ast.NewIdent("Type")}}
			want = name
		}
		got, panicked := observeSortingName(decl)
		if panicked != panicExpected || got != want {
			t.Fatalf("shape %d variant %d name %q: got %q with panic %t, want %q with panic %t",
				shape, variant, name, got, panicked, want, panicExpected)
		}
		fmt.Fprint(out, shape)
		for j := range len(name) {
			fmt.Fprintf(out, " %d", name[j])
		}
		if panicExpected {
			fmt.Fprintln(out, "~panic")
		} else {
			bytes := make([]string, len(want))
			for j := range len(want) {
				bytes[j] = strconv.Itoa(int(want[j]))
			}
			fmt.Fprintf(out, "~name:%s\n", strings.Join(bytes, ","))
		}
	}

	for shape := range 8 {
		for variant, name := range []string{"", "Z", "é", "A\x00B", "\xff"} {
			emit(shape, variant, name)
		}
	}
	for i := range 256 {
		emit(7, i%5, string([]byte{byte(i)}))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			name := make([]byte, rng.IntN(25))
			for i := range name {
				name[i] = byte(rng.Uint32())
			}
			emit(rng.IntN(8), rng.IntN(5), string(name))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
