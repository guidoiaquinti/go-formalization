package types

import (
	"bufio"
	"fmt"
	"go/token"
	"os"
	"testing"
)

func TestGoLeanTypesAssignOp(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_ASSIGN_OP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	operators := map[token.Token]token.Token{
		token.ADD_ASSIGN: token.ADD, token.SUB_ASSIGN: token.SUB,
		token.MUL_ASSIGN: token.MUL, token.QUO_ASSIGN: token.QUO, token.REM_ASSIGN: token.REM,
		token.AND_ASSIGN: token.AND, token.OR_ASSIGN: token.OR, token.XOR_ASSIGN: token.XOR,
		token.SHL_ASSIGN: token.SHL, token.SHR_ASSIGN: token.SHR, token.AND_NOT_ASSIGN: token.AND_NOT,
	}
	tokens := []token.Token{
		token.ILLEGAL, token.EOF, token.COMMENT,
		token.IDENT, token.INT, token.FLOAT, token.IMAG, token.CHAR, token.STRING,
		token.ADD, token.SUB, token.MUL, token.QUO, token.REM,
		token.AND, token.OR, token.XOR, token.SHL, token.SHR, token.AND_NOT,
		token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN, token.QUO_ASSIGN, token.REM_ASSIGN,
		token.AND_ASSIGN, token.OR_ASSIGN, token.XOR_ASSIGN, token.SHL_ASSIGN, token.SHR_ASSIGN, token.AND_NOT_ASSIGN,
		token.LAND, token.LOR, token.ARROW, token.INC, token.DEC,
		token.EQL, token.LSS, token.GTR, token.ASSIGN, token.NOT, token.NEQ, token.LEQ, token.GEQ,
		token.DEFINE, token.ELLIPSIS,
		token.LPAREN, token.LBRACK, token.LBRACE, token.COMMA, token.PERIOD,
		token.RPAREN, token.RBRACK, token.RBRACE, token.SEMICOLON, token.COLON,
		token.BREAK, token.CASE, token.CHAN, token.CONST, token.CONTINUE,
		token.DEFAULT, token.DEFER, token.ELSE, token.FALLTHROUGH, token.FOR,
		token.FUNC, token.GO, token.GOTO, token.IF, token.IMPORT,
		token.INTERFACE, token.MAP, token.PACKAGE, token.RANGE, token.RETURN,
		token.SELECT, token.STRUCT, token.SWITCH, token.TYPE, token.VAR, token.TILDE,
	}
	for _, op := range tokens {
		want, ok := operators[op]
		if !ok {
			want = token.ILLEGAL
		}
		got := assignOp(op)
		if got != want {
			t.Fatalf("assignOp(%s) = %s, want %s", op, got, want)
		}
		fmt.Fprintf(rows, "%d|%d\n", op, got)
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
