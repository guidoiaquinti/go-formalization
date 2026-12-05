package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerRecordCommaOk(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_RECORD_COMMA_OK"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "decls.go", `package fixture
type Count int
type OK bool
var M map[int]int
var B map[int]bool
var C chan Count
var X any
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg := NewPackage("probe/commaok", "fixture")
	var diagnostics []Error
	info := new(Info)
	check := NewChecker(&Config{Error: func(err error) {
		diagnostics = append(diagnostics, err.(Error))
	}}, fs, pkg, info)
	if err := check.Files([]*ast.File{file}); err != nil {
		t.Fatal(err)
	}
	check.scope = pkg.Scope()
	check.version = go1_27
	check.usedVars = make(map[*Var]bool)
	check.usedPkgNames = make(map[*PkgName]bool)
	namedCount, namedOK := pkg.Scope().Lookup("Count").Type(), pkg.Scope().Lookup("OK").Type()
	typeIDs := map[Type]int{Typ[Int]: 1, Typ[Bool]: 2, Typ[String]: 3, namedCount: 4, namedOK: 5}
	typeID := func(typ Type) int {
		t.Helper()
		if id := typeIDs[typ]; id != 0 {
			return id
		}
		t.Fatalf("unexpected basic or named type %v", typ)
		return 0
	}
	values := map[constant.Value]int{nil: 0}
	valueID := func(val constant.Value) int {
		if id, ok := values[val]; ok {
			return id
		}
		id := len(values)
		values[val] = id
		return id
	}
	parse := func(text string, offset int) ast.Expr {
		t.Helper()
		e, err := parser.ParseExprFrom(fs, "expr.go", strings.Repeat(" ", offset)+text, 0)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	position := func(p token.Pos) int { return fs.Position(p).Offset }
	flag := func(x bool) int {
		if x {
			return 1
		}
		return 0
	}
	run := func(text string, offset int, enabled, valid, named bool) {
		t.Helper()
		info.Types = nil
		if enabled {
			info.Types = make(map[ast.Expr]TypeAndValue)
		}
		e := parse(text, offset)
		a, commaOK := check.multiExpr(e, true)
		if !commaOK || len(a) != 2 || !a[0].isValid() || len(diagnostics) != 0 {
			t.Fatalf("%s: invalid comma-ok setup (%v, %v)", text, a, diagnostics)
		}
		first := a[0].typ()
		second := Type(Typ[Bool])
		if named {
			second = namedOK
		}
		check.assignment(a[1], second, "fixture comma-ok assignment")
		if a[1].typ() != second || len(diagnostics) != 0 {
			t.Fatalf("%s: second operand setup failed (%v, %v)", text, a[1], diagnostics)
		}
		if !valid {
			target := Type(Typ[String])
			if first == target {
				target = Typ[Int]
			}
			check.assignment(a[0], target, "fixture first-result assignment")
			if a[0].isValid() || len(diagnostics) != 1 || diagnostics[0].go116code != IncompatibleAssign {
				t.Fatalf("%s: invalid assignment control failed (%v, %v)", text, a[0], diagnostics)
			}
			diagnostics = diagnostics[:0]
			check.firstErr = nil
		}
		other := parse(text, offset)
		check.rawExpr(nil, new(operand), other, nil, true)
		if len(diagnostics) != 0 {
			t.Fatalf("%s: distinct expression setup produced %v", text, diagnostics)
		}
		nodes := []ast.Expr{other}
		for child := e; ; {
			nodes = append(nodes, child)
			p, ok := child.(*ast.ParenExpr)
			if !ok {
				break
			}
			child = p.X
		}
		fmt.Fprintf(rows, "%d %d %d %d %d", flag(enabled), flag(valid), typeID(first), typeID(second), len(nodes)-1)
		for i, node := range nodes[1:] {
			fmt.Fprintf(rows, " %d %d", i+1, position(node.Pos()))
		}
		beforeLen := len(info.Types)
		if enabled {
			for i, node := range nodes {
				entry, ok := info.Types[node]
				if !ok {
					t.Fatalf("%s: absent initial type record at node %d", text, i)
				}
				fmt.Fprintf(rows, " %d %d %d %d", i, entry.mode, valueID(entry.Value), typeID(entry.Type))
			}
		}
		check.recordCommaOkTypes(e, a)
		if len(info.Types) != beforeLen || len(diagnostics) != 0 || (info.Types != nil) != enabled {
			t.Fatalf("%s: unexpected recording state", text)
		}
		if !enabled {
			fmt.Fprintln(rows, "|-")
			return
		}
		var records []string
		tuples := make(map[*Tuple]bool)
		for i, node := range nodes {
			entry, ok := info.Types[node]
			if !ok {
				t.Fatalf("%s: lost type record at node %d", text, i)
			}
			descriptor := ""
			if tuple, ok := entry.Type.(*Tuple); ok {
				if tuple.Len() != 2 || tuples[tuple] {
					t.Fatalf("%s: invalid or shared tuple at node %d", text, i)
				}
				tuples[tuple] = true
				for j := 0; j < tuple.Len(); j++ {
					v := tuple.At(j)
					if v.Name() != "" || v.Pkg() != pkg || v.Pos() != node.Pos() || v.Kind() != LocalVar {
						t.Fatalf("%s: tuple variable %d has unexpected descriptor %v", text, j, v)
					}
				}
				descriptor = fmt.Sprintf("t%d/%d@%d", typeID(tuple.At(0).Type()), typeID(tuple.At(1).Type()),
					position(tuple.At(0).Pos()))
			} else {
				descriptor = fmt.Sprintf("s%d", typeID(entry.Type))
			}
			records = append(records, fmt.Sprintf("%d:%d:%d:%s", i, entry.mode, valueID(entry.Value), descriptor))
		}
		fmt.Fprintf(rows, "|%s\n", strings.Join(records, ","))
	}
	for _, base := range []string{"M[0]", "B[0]", "<-C", "X.(string)"} {
		for depth := 0; depth <= 5; depth++ {
			text := strings.Repeat("(", depth) + base + strings.Repeat(")", depth)
			for _, offset := range []int{0, 3, 8} {
				for _, enabled := range []bool{false, true} {
					for _, valid := range []bool{false, true} {
						for _, named := range []bool{false, true} {
							run(text, offset, enabled, valid, named)
						}
					}
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
