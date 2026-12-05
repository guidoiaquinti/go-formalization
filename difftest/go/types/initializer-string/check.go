package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"log"
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func expression(tag, i, j int) ast.Expr {
	x := ast.NewIdent("x" + strconv.Itoa(i))
	y := ast.NewIdent("x" + strconv.Itoa(j))
	integer := ast.NewIdent("int")
	switch tag {
	case 0:
		return ast.NewIdent("根")
	case 1:
		return &ast.BasicLit{Kind: token.INT, Value: strconv.Itoa(i)}
	case 2:
		return &ast.BinaryExpr{X: x, Op: token.ADD, Y: y}
	case 3:
		return &ast.ParenExpr{X: &ast.BinaryExpr{X: x, Op: token.QUO, Y: y}}
	case 4:
		return &ast.SelectorExpr{X: x, Sel: ast.NewIdent("Field")}
	case 5:
		return &ast.IndexExpr{X: x, Index: y}
	case 6:
		return &ast.SliceExpr{X: x, High: y}
	case 7:
		return &ast.CallExpr{Fun: ast.NewIdent("f"), Args: []ast.Expr{x, y}, Ellipsis: token.Pos(1)}
	case 8:
		return &ast.CompositeLit{Type: &ast.ArrayType{Elt: integer},
			Elts: []ast.Expr{&ast.BasicLit{Kind: token.INT, Value: "1"}}}
	case 9:
		return &ast.TypeAssertExpr{X: x, Type: integer}
	case 10:
		return nil
	default:
		return &ast.BadExpr{}
	}
}

func observe(init *types.Initializer) (out string) {
	defer func() {
		if failure := recover(); failure != nil {
			if _, ok := failure.(runtime.Error); !ok {
				panic(failure)
			}
			out = "panic"
		}
	}()
	text := init.String()
	bytes := make([]string, len(text))
	for i := range len(text) {
		bytes[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(bytes, ",")
}

func main() {
	var input strings.Builder
	var wants []string
	add := func(init *types.Initializer, tag, i, j int) {
		wants = append(wants, observe(init))
		if init == nil {
			fmt.Fprintln(&input, -1)
			return
		}
		fmt.Fprintf(&input, "%d %d %d %d", tag, i, j, len(init.Lhs))
		for _, variable := range init.Lhs {
			if variable == nil {
				fmt.Fprint(&input, " -1")
				continue
			}
			name := variable.Name()
			fmt.Fprint(&input, " ", len(name))
			for k := range len(name) {
				fmt.Fprint(&input, " ", name[k])
			}
		}
		fmt.Fprintln(&input)
	}
	pkg := types.NewPackage("example.org/initializer", "initializer")
	catalog := []*types.Var{
		types.NewVar(token.NoPos, pkg, "a", types.Typ[types.Int]),
		types.NewVar(token.NoPos, pkg, "β", types.Typ[types.Int]),
		types.NewVar(token.NoPos, pkg, "", types.Typ[types.Int]),
		types.NewVar(token.NoPos, pkg, "\xff", types.Typ[types.Int]),
		nil,
	}
	add(nil, 0, 0, 0)
	add(&types.Initializer{Lhs: []*types.Var{}, Rhs: expression(10, 0, 0)}, 10, 0, 0)
	for length, patterns := 0, 1; length <= 3; length, patterns = length+1, 5*patterns {
		for code := range patterns {
			var lhs []*types.Var
			for i := 0; i < length; i++ {
				lhs = append(lhs, catalog[code%5])
				code /= 5
			}
			for tag := range 12 {
				add(&types.Initializer{Lhs: lhs, Rhs: expression(tag, 7, 23)}, tag, 7, 23)
			}
		}
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "initialization.go", `package initializer
var X, Y = makePair()
var Z = (X+Y)
func makePair() (int, int) { return 1, 2 }
`, 0)
	if err != nil {
		log.Fatal(err)
	}
	info := &types.Info{}
	config := &types.Config{}
	if _, err := config.Check(pkg.Path(), fset, []*ast.File{file}, info); err != nil {
		log.Fatal(err)
	}
	if len(info.InitOrder) != 2 || len(info.InitOrder[0].Lhs) != 2 || len(info.InitOrder[1].Lhs) != 1 {
		log.Fatalf("unexpected initializer graph: %+v", info.InitOrder)
	}
	add(info.InitOrder[0], 12, 0, 0)
	add(info.InitOrder[1], 13, 0, 0)

	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for trial := range 20000 {
			tag, i, j := random.IntN(12), random.IntN(10_000), random.IntN(10_000)
			lhs := make([]*types.Var, random.IntN(13))
			for k := range lhs {
				name := make([]byte, random.IntN(13))
				for n := range name {
					name[n] = byte(random.Uint64())
				}
				lhs[k] = types.NewVar(token.Pos(k+1), pkg, string(name), types.Typ[types.Int])
			}
			if trial%5 == 0 && len(lhs) != 0 {
				lhs[random.IntN(len(lhs))] = nil
			}
			add(&types.Initializer{Lhs: lhs, Rhs: expression(tag, i, j)}, tag, i, j)
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-initializer-string", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case %d: Lean returned %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d go/types.Initializer.String profiles.\n", len(wants))
}
