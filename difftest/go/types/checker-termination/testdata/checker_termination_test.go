package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerTermination(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_TERMINATION"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	var source strings.Builder
	source.WriteString("package fixture\nvar C chan int\nvar I int\nvar X any\n")
	header := []string{
		"func B() {}", "func Shadow(panic func(int)) { panic(0) }",
		"func ShadowParen(panic func(int)) { (panic)(0) }",
	}
	for _, declaration := range header {
		source.WriteString(declaration + "\n")
	}
	cases := []string{
		"return", "panic(0)", "(panic)(0)", "B()", "I++", "I = 1", "C <- 0", "go B()", "defer B()",
		"{return;;;}", "for {}", "for true {}", "for { for { break } }", "for { break }",
		"for range []int{1} { return }", "for { for range []int{1} { break } }",
		"select {}", "select { default: break }", "switch I { case 1: fallthrough; default: return }",
		"switch I { case 1: return }", "switch I { default: return }",
		"if I == 0 { return }", "if I == 0 { return } else { return }",
		"goto Outer; Outer: for { for { break Outer } }",
		"goto Outer; Outer: for { for { break } }",
		"goto Outer; Outer: for { if I == 0 { break Outer } }",
		"goto Outer; Outer: switch { default: for { break Outer }; return }",
		"goto Outer; Outer: select { default: for { break Outer }; return }",
		"goto Outer; Outer: for { switch { default: break } }",
		"goto Outer; Outer: for { switch { default: break Outer } }",
		"goto Outer; Outer: for { select { default: break Outer } }",
		"goto Outer; Outer: for { for range []int{1} { break Outer } }",
	}
	atoms := []string{"return", "panic(0)", "B()", "for {}", "for { break }", "select {}", "{}", "I = 0"}
	for _, a := range atoms {
		for _, b := range atoms {
			for _, form := range []string{
				"{%s; %s;;}", "if I == 0 { %s } else { %s }",
				"switch I { case 0: %s; default: %s }",
				"switch X.(type) { case int: %s; default: %s }",
				"switch I { case 0: %s; case 1: %s }",
				"select { case <-C: %s; default: %s }",
			} {
				cases = append(cases, fmt.Sprintf(form, a, b))
			}
		}
	}
	for i, body := range cases {
		fmt.Fprintf(&source, "func Test%d() { %s }\n", i, body)
	}
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "statement.go", source.String(), 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &Info{Uses: map[*ast.Ident]Object{}}
	pkg := NewPackage("probe/termination", "fixture")
	check := NewChecker(nil, fs, pkg, info)
	if err := check.Files([]*ast.File{file}); err != nil {
		t.Fatal(err)
	}

	// Files restores the per-function environment, including its panic-call map.
	// Replay the resolved builtin calls in a checker with a result parameter,
	// the same context in which the checker records panic calls for termination.
	replay := NewChecker(nil, fs, pkg, nil)
	replay.scope = pkg.Scope()
	replay.version = go1_27
	result := NewVar(token.NoPos, pkg, "", Typ[Int])
	replay.sig = NewSignatureType(nil, nil, nil, nil, NewTuple(result), false)
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name, ok := ast.Unparen(call.Fun).(*ast.Ident)
		if ok && info.Uses[name] == Universe.Lookup("panic") {
			var x operand
			replay.callExpr(&x, call)
			if !replay.isPanic[call] {
				t.Fatalf("checker did not record resolved panic at %v", fs.Position(call.Pos()))
			}
		}
		return true
	})

	var wire []string
	emit := func(values ...int) {
		for _, n := range values {
			wire = append(wire, strconv.Itoa(n))
		}
	}
	flag := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	labels := map[string]int{}
	labelID := func(id *ast.Ident) int {
		if id == nil {
			return -1
		}
		if n, ok := labels[id.Name]; ok {
			return n
		}
		n := len(labels) + 1
		labels[id.Name] = n
		return n
	}
	var statement func(ast.Stmt)
	block := func(stmts []ast.Stmt) {
		emit(8, len(stmts))
		for _, s := range stmts {
			statement(s)
		}
	}
	switchArms := func(stmts []ast.Stmt) {
		emit(12, len(stmts))
		for _, s := range stmts {
			arm := s.(*ast.CaseClause)
			emit(flag(arm.List == nil))
			block(arm.Body)
		}
	}
	statement = func(s ast.Stmt) {
		switch s := s.(type) {
		case *ast.DeclStmt, *ast.AssignStmt, *ast.SendStmt, *ast.IncDecStmt, *ast.GoStmt, *ast.DeferStmt:
			emit(0)
		case *ast.EmptyStmt:
			emit(1)
		case *ast.ExprStmt:
			predeclared := false
			if call, ok := ast.Unparen(s.X).(*ast.CallExpr); ok {
				if name, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
					predeclared = info.Uses[name] == Universe.Lookup("panic")
				}
			}
			emit(2, flag(predeclared))
		case *ast.ReturnStmt:
			emit(3)
		case *ast.BranchStmt:
			switch s.Tok {
			case token.GOTO:
				emit(4)
			case token.FALLTHROUGH:
				emit(5)
			case token.BREAK:
				emit(6, labelID(s.Label))
			case token.CONTINUE:
				emit(0)
			default:
				t.Fatalf("unexpected branch: %v", s.Tok)
			}
		case *ast.LabeledStmt:
			emit(7, labelID(s.Label))
			statement(s.Stmt)
		case *ast.BlockStmt:
			block(s.List)
		case *ast.IfStmt:
			emit(9, flag(s.Else != nil))
			statement(s.Body)
			if s.Else != nil {
				statement(s.Else)
			}
		case *ast.ForStmt:
			emit(10, flag(s.Cond != nil))
			statement(s.Body)
		case *ast.RangeStmt:
			emit(11)
			statement(s.Body)
		case *ast.SwitchStmt:
			switchArms(s.Body.List)
		case *ast.TypeSwitchStmt:
			switchArms(s.Body.List)
		case *ast.SelectStmt:
			emit(13, len(s.Body.List))
			for _, item := range s.Body.List {
				block(item.(*ast.CommClause).Body)
			}
		default:
			t.Fatalf("unexpected statement %T", s)
		}
	}
	clauseLists := map[*ast.BlockStmt]bool{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			s, ok := n.(ast.Stmt)
			if !ok {
				return true
			}
			switch node := s.(type) {
			case *ast.SwitchStmt:
				clauseLists[node.Body] = true
			case *ast.TypeSwitchStmt:
				clauseLists[node.Body] = true
			case *ast.SelectStmt:
				clauseLists[node.Body] = true
			case *ast.BlockStmt:
				if clauseLists[node] {
					return true
				}
			case *ast.CaseClause, *ast.CommClause:
				return true // The enclosing statement supplies the clause context.
			}
			wire = wire[:0]
			statement(s)
			fmt.Fprintf(rows, "%s|%t\n", strings.Join(wire, " "), replay.isTerminating(s, ""))
			return true
		})
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
