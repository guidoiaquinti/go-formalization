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

func TestGoLeanTypesCheckerUpdateExprValue(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_UPDATE_EXPR_VALUE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	pkg := NewPackage("probe/valueupdate", "valueupdate")
	info := &Info{Types: map[ast.Expr]TypeAndValue{}}
	check := NewChecker(nil, fs, pkg, info)
	check.scope = Universe
	check.version = go1_27
	check.usedVars = make(map[*Var]bool)
	check.usedPkgNames = make(map[*PkgName]bool)
	parse := func(src string) ast.Expr {
		t.Helper()
		e, err := parser.ParseExprFrom(fs, "expression.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	var nodes []ast.Expr
	var originals []exprInfo
	for i, src := range []string{"17", "17", "nil"} {
		e := parse(src)
		var x operand
		check.rawExpr(nil, &x, e, nil, true)
		if i == 1 {
			check.rememberUntyped(e, true, x.mode(), x.typ().(*Basic), x.val)
		}
		entry, ok := check.untyped[e]
		if !ok {
			t.Fatalf("checker did not record untyped expression %s", src)
		}
		nodes = append(nodes, e)
		originals = append(originals, entry)
	}
	typed := parse("float32(0.1)")
	check.rawExpr(nil, new(operand), typed, nil, true)
	typedEntry, ok := info.Types[typed]
	if !ok {
		t.Fatal("checker did not record the typed control")
	}
	typedCount := len(info.Types)
	values := []constant.Value{
		nil, constant.MakeInt64(17), constant.MakeInt64(0), constant.MakeBool(true), constant.MakeString("text"),
		constant.MakeFromLiteral("0.1", token.FLOAT, 0), constant.MakeUnknown(),
	}
	ids := map[constant.Value]int{nil: 0}
	valueID := func(v constant.Value) int {
		if id, ok := ids[v]; ok {
			return id
		}
		id := len(ids)
		ids[v] = id
		return id
	}
	for _, value := range values {
		valueID(value)
	}
	flag := func(x bool) int {
		if x {
			return 1
		}
		return 0
	}
	snapshot := func() string {
		if check.untyped == nil {
			return "-"
		}
		fields := make([]string, len(nodes))
		count := 0
		for i, e := range nodes {
			fields[i] = "_"
			if entry, ok := check.untyped[e]; ok {
				fields[i] = fmt.Sprintf("%t/%d/%d/%d", entry.isLhs, entry.mode, entry.typ.Kind(), valueID(entry.val))
				count++
			}
		}
		if count != len(check.untyped) {
			t.Fatalf("unexpected expression-cache entry: %v", check.untyped)
		}
		return strings.Join(fields, ",")
	}
	for shape, members := range [][]int{nil, {}, {0}, {0, 1, 2}, {1, 2}} {
		for target := range nodes {
			for _, first := range values {
				for _, second := range values {
					check.untyped = nil
					if shape != 0 {
						check.untyped = make(map[ast.Expr]exprInfo)
					}
					fmt.Fprintf(rows, "%d %d %d %d", flag(shape != 0), target, valueID(first), valueID(second))
					for _, i := range members {
						entry := originals[i]
						check.untyped[nodes[i]] = entry
						fmt.Fprintf(rows, " %d %d %d %d %d", i,
							flag(entry.isLhs), entry.mode, entry.typ.Kind(), valueID(entry.val))
					}
					check.updateExprVal(nodes[target], first)
					firstState := snapshot()
					check.updateExprVal(nodes[target], second)
					fmt.Fprintf(rows, "|%s;%s\n", firstState, snapshot())
					if len(info.Types) != typedCount || info.Types[typed] != typedEntry {
						t.Fatal("updating the untyped cache changed the published typed record")
					}
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
