package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

type checkerBuiltinImporter struct{}

func (checkerBuiltinImporter) Import(path string) (*Package, error) {
	if path == "unsafe" {
		return Unsafe, nil
	}
	return nil, fmt.Errorf("unexpected import %q", path)
}

func TestGoLeanTypesCheckerRecordBuiltin(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_RECORD_BUILTIN"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "decls.go", `package fixture
import "unsafe"
func fixture(values []byte, ptr unsafe.Pointer) {
	_ = len(values)
	_ = cap(values)
	_ = unsafe.Add(ptr, uintptr(1))
	_ = unsafe.Slice((*byte)(ptr), 2)
}`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &Info{Types: map[ast.Expr]TypeAndValue{}}
	pkg := NewPackage("probe/builtin", "fixture")
	check := NewChecker(&Config{Importer: checkerBuiltinImporter{}}, fs, pkg, info)
	if err := check.Files([]*ast.File{file}); err != nil {
		t.Fatal(err)
	}
	var signatures []*Signature
	signatureIDs := map[Type]int{Typ[Int]: 0}
	function := file.Decls[1].(*ast.FuncDecl)
	for _, statement := range function.Body.List {
		call := statement.(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
		tv := info.Types[call.Fun]
		sig, ok := tv.Type.(*Signature)
		if !ok || !tv.IsBuiltin() || signatureIDs[sig] != 0 {
			t.Fatalf("unexpected builtin type %v", tv)
		}
		signatures = append(signatures, sig)
		signatureIDs[sig] = len(signatures)
	}
	value := constant.MakeInt64(17)
	render := func(id int, tv TypeAndValue) string {
		t.Helper()
		ty, known := signatureIDs[tv.Type]
		if !known {
			t.Fatalf("unexpected type in recorded data: %v", tv.Type)
		}
		val := 0
		if tv.Value != nil {
			if tv.Value != value {
				t.Fatalf("unexpected constant value %v", tv.Value)
			}
			val = 1
		}
		return fmt.Sprintf("%d:%d:%d:%d", id, tv.mode, ty, val)
	}
	for i, name := range []string{"len", "cap", "unsafe.Add", "unsafe.Slice"} {
		for depth := 0; depth <= 6; depth++ {
			src := strings.Repeat("(", depth) + name + strings.Repeat(")", depth)
			expression, err := parser.ParseExprFrom(fs, "builtin.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			var nodes []ast.Expr
			var shape []int
			chain := expression
			for chain != nil {
				id := len(nodes)
				nodes = append(nodes, chain)
				switch x := chain.(type) {
				case *ast.ParenExpr:
					shape = append(shape, 2, id)
					chain = x.X
				case *ast.Ident:
					shape = append(shape, 0, id)
					chain = nil
				case *ast.SelectorExpr:
					shape = append(shape, 1, id, id+1, id+2)
					nodes = append(nodes, x.X, x.Sel)
					chain = nil
				default:
					t.Fatalf("unexpected builtin expression %T", chain)
				}
			}
			// A separate node may carry identical spelling without sharing a record.
			nodes = append(nodes, ast.NewIdent(name))
			for state := 0; state < 3; state++ {
				for _, second := range signatures {
					info.Types = nil
					flag := 0
					if state != 0 {
						info.Types = make(map[ast.Expr]TypeAndValue)
						flag = 1
					}
					fmt.Fprintf(rows, "%d %d %d %d", flag, len(shape), signatureIDs[signatures[i]], signatureIDs[second])
					for _, component := range shape {
						fmt.Fprintf(rows, " %d", component)
					}
					if state == 2 {
						prior := TypeAndValue{mode: constant_, Type: Typ[Int], Value: value}
						for id, node := range nodes {
							info.Types[node] = prior
							fmt.Fprintf(rows, " %d %d %d %d", id, prior.mode, signatureIDs[prior.Type], 1)
						}
					}
					var snapshots []string
					for _, signature := range []*Signature{signatures[i], second} {
						check.recordBuiltinType(expression, signature)
						if info.Types == nil {
							snapshots = append(snapshots, "-")
							continue
						}
						var records []string
						for id, node := range nodes {
							if tv, ok := info.Types[node]; ok {
								records = append(records, render(id, tv))
							}
						}
						if len(records) != len(info.Types) {
							t.Fatalf("%s: extra records (have %d, known %d)", src, len(info.Types), len(records))
						}
						snapshots = append(snapshots, strings.Join(records, ","))
					}
					fmt.Fprintf(rows, "|%s\n", strings.Join(snapshots, ";"))
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
