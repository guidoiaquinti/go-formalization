package doc

import (
	"go/ast"
	"go/token"
	"testing"
)

func TestGoLeanFilterDeclReview(t *testing.T) {
	checkConst := func(call func(*reader, ast.Decl) bool) bool {
		originalType := &ast.Ident{Name: "int", NamePos: 2}
		hidden := &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("hidden")}, Type: originalType}
		visible := &ast.ValueSpec{Names: []*ast.Ident{{Name: "Visible", NamePos: 10}}}
		backing := make([]ast.Spec, 2, 4)
		backing[0], backing[1] = hidden, visible
		decl := &ast.GenDecl{Tok: token.CONST, Specs: backing}
		kept := call(new(reader), decl)
		copied, ok := visible.Type.(*ast.Ident)
		return kept && len(decl.Specs) == 1 && cap(decl.Specs) == 4 &&
			&decl.Specs[0] == &backing[0] && decl.Specs[0] == visible &&
			ok && copied != originalType && copied.Name == "int" && copied.Pos() == visible.Pos()
	}
	if !checkConst((*reader).filterDecl) {
		t.Fatal("filterDecl lost the declaration token, inherited type, or resulting slice header")
	}
	if checkConst(func(r *reader, decl ast.Decl) bool {
		gen := decl.(*ast.GenDecl)
		gen.Specs = r.filterSpecList(gen.Specs, token.VAR)
		return len(gen.Specs) > 0
	}) {
		t.Fatal("control did not reject replacing the declaration token with VAR")
	}

	hidden := &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("hidden")}, Type: ast.NewIdent("int")}
	visible := &ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("Visible")}, Type: ast.NewIdent("int")}
	var broken *ast.ValueSpec
	backing := []ast.Spec{hidden, visible, broken}
	decl := &ast.GenDecl{Tok: token.VAR, Specs: backing}
	failed := func() (panicked bool) {
		defer func() { panicked = recover() != nil }()
		new(reader).filterDecl(decl)
		return false
	}()
	if !failed || len(decl.Specs) != 3 || &decl.Specs[0] != &backing[0] ||
		backing[0] != visible || backing[1] != visible || backing[2] != broken {
		t.Fatal("filterDecl must keep the original slice header and earlier compaction on panic")
	}
	if !new(reader).filterDecl(&ast.FuncDecl{Name: ast.NewIdent("Éxported")}) ||
		new(reader).filterDecl(&ast.FuncDecl{Name: ast.NewIdent("éXported")}) {
		t.Fatal("filterDecl must use the first Unicode rune to classify function names")
	}
}
