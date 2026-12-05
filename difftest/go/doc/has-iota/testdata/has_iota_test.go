package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanHasIota(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_HAS_IOTA_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(spec ast.Spec, want bool) {
		t.Helper()
		var row strings.Builder
		ast.Inspect(spec, func(node ast.Node) bool {
			switch id := node.(type) {
			case nil:
				// Inspect reports an extra nil after each node. Preorder does not.
			case *ast.Ident:
				unbound := 0
				if id.Obj == nil {
					unbound = 1
				}
				fmt.Fprintf(&row, " %d %d", unbound, len(id.Name))
				for j := range len(id.Name) {
					fmt.Fprintf(&row, " %d", id.Name[j])
				}
			default:
				row.WriteString(" -1")
			}
			return true
		})
		if got := hasIota(spec); got != want {
			t.Fatalf("hasIota(%T), preorder%s: got %t, want %t", spec, row.String(), got, want)
		}
		fmt.Fprintf(out, "%s~%t\n", row.String(), want)
	}

	unbound := ast.NewIdent("iota")
	shadow := &ast.Ident{Name: "iota", Obj: &ast.Object{Kind: ast.Con, Name: "iota"}}
	value := func(exprs ...ast.Expr) *ast.ValueSpec {
		return &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("X")}, Values: exprs}
	}
	for _, tc := range []struct {
		spec ast.Spec
		want bool
	}{
		{value(), false},
		{value(unbound), true},
		{value(shadow), false},
		{value(shadow, unbound), true},
		{value(ast.NewIdent("Iota"), ast.NewIdent("iota\xff"), ast.NewIdent("iota\x00")), false},
		{value(&ast.BasicLit{Kind: token.STRING, Value: "`iota`"}), false},
		{&ast.ValueSpec{Names: []*ast.Ident{unbound}}, true},
		{&ast.ImportSpec{Name: unbound, Path: &ast.BasicLit{Kind: token.STRING, Value: "\"example\""}}, true},
		{&ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: "\"iota\""}}, false},
		{&ast.TypeSpec{Name: ast.NewIdent("T"), Type: &ast.ArrayType{Len: unbound, Elt: ast.NewIdent("int")}}, true},
		{value(&ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: unbound}), true},
		{value(&ast.ParenExpr{X: &ast.UnaryExpr{Op: token.SUB, X: shadow}}), false},
	} {
		emit(tc.spec, tc.want)
	}

	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			want := false
			leaf := func() ast.Expr {
				switch rng.IntN(10) {
				case 0:
					want = true
					return unbound
				case 1, 2:
					return shadow
				case 3:
					return &ast.BasicLit{Kind: token.STRING, Value: "`iota`"}
				case 4:
					return ast.NewIdent("Iota")
				case 5:
					return ast.NewIdent("iota\x00")
				default:
					raw := make([]byte, rng.IntN(9))
					for i := range raw {
						raw[i] = byte(rng.Uint32())
					}
					name := string(raw)
					want = want || name == "iota"
					return ast.NewIdent(name)
				}
			}
			exprs := make([]ast.Expr, rng.IntN(7))
			for i := range exprs {
				switch rng.IntN(4) {
				case 0:
					exprs[i] = leaf()
				case 1:
					exprs[i] = &ast.ParenExpr{X: &ast.UnaryExpr{Op: token.ADD, X: leaf()}}
				case 2:
					exprs[i] = &ast.BinaryExpr{X: leaf(), Op: token.ADD, Y: leaf()}
				case 3:
					exprs[i] = &ast.CallExpr{Fun: leaf(), Args: []ast.Expr{leaf(), leaf()}}
				}
			}
			emit(value(exprs...), want)
		}
	}

	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
