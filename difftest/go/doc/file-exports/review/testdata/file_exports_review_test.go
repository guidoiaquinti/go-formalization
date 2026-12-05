package doc

import (
	"go/ast"
	"slices"
	"testing"
)

type exportPass func(*reader, *ast.File)

func observeExportPass(pass exportPass, src *ast.File) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	pass(&reader{}, src)
	return false
}

func nondestructiveExportPass(r *reader, src *ast.File) {
	accepted := make([]ast.Decl, 0, cap(src.Decls))
	for _, decl := range src.Decls {
		if r.filterDecl(decl) {
			accepted = append(accepted, decl)
		}
	}
	src.Decls = accepted
}

func eagerShrinkExportPass(r *reader, src *ast.File) {
	original := src.Decls
	src.Decls = src.Decls[:0]
	for _, decl := range original {
		if r.filterDecl(decl) {
			src.Decls = append(src.Decls, decl)
		}
	}
}

func TestGoLeanFileExportsReview(t *testing.T) {
	stable := func(pass exportPass) bool {
		drop := &ast.FuncDecl{Name: ast.NewIdent("private")}
		first := &ast.FuncDecl{Name: ast.NewIdent("First")}
		second := &ast.FuncDecl{Name: ast.NewIdent("Ω")}
		unvisited := &ast.FuncDecl{}
		backing := []ast.Decl{drop, first, drop, second, first, unvisited}
		marker := ast.NewIdent("pkg")
		src := &ast.File{Decls: backing[:5], Name: marker}
		if observeExportPass(pass, src) || !slices.Equal(src.Decls, []ast.Decl{first, second, first}) ||
			len(src.Decls) != 3 || cap(src.Decls) != 6 || src.Name != marker {
			return false
		}
		return &src.Decls[0] == &backing[0] &&
			slices.Equal(backing, []ast.Decl{first, second, first, second, first, unvisited})
	}
	partialPanic := func(pass exportPass) bool {
		drop := &ast.FuncDecl{Name: ast.NewIdent("private")}
		keep := &ast.FuncDecl{Name: ast.NewIdent("Keep")}
		failure := &ast.FuncDecl{}
		unvisited := &ast.FuncDecl{Name: ast.NewIdent("Later")}
		backing := []ast.Decl{drop, keep, failure, unvisited}
		src := &ast.File{Decls: backing}
		return observeExportPass(pass, src) &&
			len(src.Decls) == 4 && cap(src.Decls) == 4 && &src.Decls[0] == &backing[0] &&
			slices.Equal(backing, []ast.Decl{keep, keep, failure, unvisited})
	}
	if !stable((*reader).fileExports) || !partialPanic((*reader).fileExports) {
		t.Fatal("fileExports must preserve stable identities and backing, including completed writes before panic")
	}
	if stable(nondestructiveExportPass) || partialPanic(nondestructiveExportPass) {
		t.Fatal("replacing the backing or deferring writes escaped the controls")
	}
	if !stable(eagerShrinkExportPass) || partialPanic(eagerShrinkExportPass) {
		t.Fatal("eager header shrink must preserve successful behavior and fail the panic witness")
	}
	for _, decls := range [][]ast.Decl{nil, {}} {
		src := &ast.File{Decls: decls}
		if observeExportPass((*reader).fileExports, src) || len(src.Decls) != 0 ||
			(src.Decls == nil) != (decls == nil) {
			t.Fatal("fileExports must preserve nilness for empty slices")
		}
	}
}
