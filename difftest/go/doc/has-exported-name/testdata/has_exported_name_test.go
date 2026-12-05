package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
	"unicode"
)

func nameReference(names []*ast.Ident) string {
	for _, id := range names {
		if id == nil {
			return "panic"
		}
		for _, first := range id.Name {
			if unicode.Is(unicode.Lu, first) {
				return "true"
			}
			break
		}
	}
	return "false"
}

func nameObservation(names []*ast.Ident) (out string) {
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	return strconv.FormatBool(hasExportedName(names))
}

func TestGoLeanHasExportedName(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_HAS_EXPORTED_NAME_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(names []*ast.Ident) {
		t.Helper()
		want := nameReference(names)
		if got := nameObservation(names); got != want {
			t.Fatalf("hasExportedName(%q) = %s, want %s", names, got, want)
		}
		kind := 1
		if names == nil {
			kind = 0
		}
		fmt.Fprint(out, kind)
		for _, id := range names {
			if id == nil {
				fmt.Fprint(out, " -1")
				continue
			}
			fmt.Fprintf(out, " %d", len(id.Name))
			for j := range len(id.Name) {
				fmt.Fprintf(out, " %d", id.Name[j])
			}
		}
		fmt.Fprintf(out, "~%s\n", want)
	}
	for i := range 256 {
		emit([]*ast.Ident{ast.NewIdent(string([]byte{byte(i)}))})
	}
	for _, names := range [][]*ast.Ident{
		nil, {}, {nil}, {ast.NewIdent(""), nil}, {ast.NewIdent("A"), nil},
		{nil, ast.NewIdent("É")}, {ast.NewIdent("é"), ast.NewIdent("É"), nil},
		{ast.NewIdent("ǅ"), ast.NewIdent("K")}, {ast.NewIdent("ǅ")},
		{ast.NewIdent("Ａ\xff")}, {ast.NewIdent("𐐀")}, {ast.NewIdent("αA")},
		{ast.NewIdent("\xffA")}, {ast.NewIdent("�A")}, {ast.NewIdent("\x00A")},
		{ast.NewIdent(""), ast.NewIdent("_"), ast.NewIdent("aA")},
	} {
		emit(names)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			names := make([]*ast.Ident, rng.IntN(13))
			for i := range names {
				random := make([]byte, rng.IntN(9))
				for j := range random {
					random[j] = byte(rng.Uint32())
				}
				var name string
				switch rng.IntN(6) {
				case 0:
					continue
				case 1:
					name = string(rune(rng.IntN(unicode.MaxRune+1))) + string(random)
				case 2:
					name = "Å" + string(random)
				case 3:
					name = "a" + string(random)
				default:
					name = string(random)
				}
				names[i] = &ast.Ident{Name: name, Obj: &ast.Object{Kind: ast.Var, Name: "Other"}}
			}
			emit(names)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
