package doc

import (
	"go/ast"
	"testing"
)

func TestGoLeanRecvStringReview(t *testing.T) {
	var nilIdent *ast.Ident
	var nilList *ast.IndexListExpr
	for _, test := range []struct {
		name string
		expr ast.Expr
		want string
	}{
		{"raw identifier", ast.NewIdent("T\x00\xff"), "T\x00\xff"},
		{"pointer to generic", &ast.StarExpr{X: &ast.IndexExpr{X: ast.NewIdent("T"), Index: ast.NewIdent("A")}}, "*T[A]"},
		{"parameter order", &ast.IndexListExpr{X: ast.NewIdent("T"), Indices: []ast.Expr{
			ast.NewIdent("B"), &ast.StarExpr{X: ast.NewIdent("Q")}, ast.NewIdent("A"),
		}}, "T[B, BADPARAM, A]"},
		{"empty indices skip base", &ast.IndexListExpr{X: nilIdent}, "BADRECV"},
		{"wrong receiver type", &ast.ParenExpr{X: ast.NewIdent("T")}, "BADRECV"},
		{"nil interface", nil, "BADRECV"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := recvString(test.expr); got != test.want {
				t.Fatalf("recvString = %q, want %q", got, test.want)
			}
		})
	}
	for _, test := range []struct {
		name string
		expr ast.Expr
	}{
		{"nil list pointer", nilList},
		{"nil identifier parameter", &ast.IndexExpr{X: ast.NewIdent("T"), Index: nilIdent}},
	} {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("recvString did not panic")
				}
			}()
			recvString(test.expr)
		})
	}
}
