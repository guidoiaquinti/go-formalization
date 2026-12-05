package doc

import (
	"go/ast"
	"testing"
)

func TestGoLeanRecvParamReview(t *testing.T) {
	var nilIdent *ast.Ident
	var nilSelector *ast.SelectorExpr
	for _, test := range []struct {
		name string
		expr ast.Expr
		want string
	}{
		{"raw name", &ast.Ident{Name: "é\x00\xff", Obj: ast.NewObj(ast.Typ, "bound")}, "é\x00\xff"},
		{"empty name", ast.NewIdent(""), ""},
		{"nil interface", nil, "BADPARAM"},
		{"typed nil selector", nilSelector, "BADPARAM"},
		{"selector", &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent("T")}, "BADPARAM"},
		{"parenthesized", &ast.ParenExpr{X: ast.NewIdent("T")}, "BADPARAM"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := recvParam(test.expr); got != test.want {
				t.Fatalf("recvParam = %q, want %q", got, test.want)
			}
		})
	}
	t.Run("typed nil identifier", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("typed nil identifier did not panic")
			}
		}()
		recvParam(nilIdent)
	})
}
