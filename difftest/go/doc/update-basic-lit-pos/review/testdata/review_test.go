package doc

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestGoLeanBasicLitPosReview(t *testing.T) {
	expr, err := parser.ParseExpr("`a\r\nb`")
	if err != nil {
		t.Fatal(err)
	}
	parsed := *expr.(*ast.BasicLit)
	if parsed.ValueEnd == token.NoPos || int(parsed.End()-parsed.Pos()) == len(parsed.Value) {
		t.Fatal("CRLF fixture must have an explicit extent distinct from its value length")
	}

	type move func(*ast.BasicLit, token.Pos)
	check := func(call move) bool {
		relocated := parsed
		call(&relocated, 23)
		if relocated.ValuePos != 23 || relocated.ValueEnd != 23+parsed.End()-parsed.Pos() ||
			relocated.Value != parsed.Value || relocated.Kind != parsed.Kind {
			return false
		}
		collision := ast.BasicLit{ValuePos: 2, ValueEnd: 1, Value: "abc", Kind: token.STRING}
		call(&collision, 1)
		return collision.ValuePos == 1 && collision.ValueEnd == token.NoPos && collision.End() == 4
	}
	if !check(updateBasicLitPos) {
		t.Error("relocation lost the explicit source extent or NoPos fallback")
	}
	if check(func(lit *ast.BasicLit, pos token.Pos) {
		lit.ValuePos = pos
		lit.ValueEnd = pos + token.Pos(len(lit.Value))
	}) {
		t.Error("control accepted recomputing the explicit end from normalized text")
	}
}
