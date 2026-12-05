package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

// The language's keyword tokens, independent of the sentinel test.
var keywordNames = []struct {
	name string
	tok  token.Token
}{
	{"break", token.BREAK}, {"case", token.CASE}, {"chan", token.CHAN}, {"const", token.CONST},
	{"continue", token.CONTINUE}, {"default", token.DEFAULT}, {"defer", token.DEFER}, {"else", token.ELSE},
	{"fallthrough", token.FALLTHROUGH}, {"for", token.FOR}, {"func", token.FUNC}, {"go", token.GO},
	{"goto", token.GOTO}, {"if", token.IF}, {"import", token.IMPORT}, {"interface", token.INTERFACE},
	{"map", token.MAP}, {"package", token.PACKAGE}, {"range", token.RANGE}, {"return", token.RETURN},
	{"select", token.SELECT}, {"struct", token.STRUCT}, {"switch", token.SWITCH}, {"type", token.TYPE},
	{"var", token.VAR},
}

var keywords = func() map[token.Token]string {
	entries := make(map[token.Token]string, len(keywordNames))
	for _, keyword := range keywordNames {
		entries[keyword.tok] = keyword.name
	}
	return entries
}()

func literal(tok token.Token) bool {
	switch tok {
	case token.IDENT, token.INT, token.FLOAT, token.IMAG, token.CHAR, token.STRING:
		return true
	default:
		return false
	}
}

func operator(tok token.Token) bool {
	switch tok {
	case token.ADD, token.SUB, token.MUL, token.QUO, token.REM,
		token.AND, token.OR, token.XOR, token.SHL, token.SHR, token.AND_NOT,
		token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN, token.QUO_ASSIGN, token.REM_ASSIGN,
		token.AND_ASSIGN, token.OR_ASSIGN, token.XOR_ASSIGN, token.SHL_ASSIGN, token.SHR_ASSIGN, token.AND_NOT_ASSIGN,
		token.LAND, token.LOR, token.ARROW, token.INC, token.DEC,
		token.EQL, token.LSS, token.GTR, token.ASSIGN, token.NOT,
		token.NEQ, token.LEQ, token.GEQ, token.DEFINE, token.ELLIPSIS,
		token.LPAREN, token.LBRACK, token.LBRACE, token.COMMA, token.PERIOD,
		token.RPAREN, token.RBRACK, token.RBRACE, token.SEMICOLON, token.COLON, token.TILDE:
		return true
	default:
		return false
	}
}

// Levels follow the binary operator order in the language grammar.
var binaryLevels = [][]token.Token{
	{token.LOR},
	{token.LAND},
	{token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ},
	{token.ADD, token.SUB, token.OR, token.XOR},
	{token.MUL, token.QUO, token.REM, token.SHL, token.SHR, token.AND, token.AND_NOT},
}

func precedence(tok token.Token) int {
	for i, level := range binaryLevels {
		for _, candidate := range level {
			if candidate == tok {
				return i + 1
			}
		}
	}
	return token.LowestPrec
}

var spellings = map[token.Token]string{
	token.ILLEGAL: "ILLEGAL", token.EOF: "EOF", token.COMMENT: "COMMENT", token.IDENT: "IDENT",
	token.INT: "INT", token.FLOAT: "FLOAT", token.IMAG: "IMAG", token.CHAR: "CHAR",
	token.STRING: "STRING", token.ADD: "+", token.SUB: "-", token.MUL: "*",
	token.QUO: "/", token.REM: "%", token.AND: "&", token.OR: "|",
	token.XOR: "^", token.SHL: "<<", token.SHR: ">>", token.AND_NOT: "&^",
	token.ADD_ASSIGN: "+=", token.SUB_ASSIGN: "-=", token.MUL_ASSIGN: "*=", token.QUO_ASSIGN: "/=",
	token.REM_ASSIGN: "%=", token.AND_ASSIGN: "&=", token.OR_ASSIGN: "|=", token.XOR_ASSIGN: "^=",
	token.SHL_ASSIGN: "<<=", token.SHR_ASSIGN: ">>=", token.AND_NOT_ASSIGN: "&^=", token.LAND: "&&",
	token.LOR: "||", token.ARROW: "<-", token.INC: "++", token.DEC: "--",
	token.EQL: "==", token.LSS: "<", token.GTR: ">", token.ASSIGN: "=",
	token.NOT: "!", token.NEQ: "!=", token.LEQ: "<=", token.GEQ: ">=",
	token.DEFINE: ":=", token.ELLIPSIS: "...", token.LPAREN: "(", token.LBRACK: "[",
	token.LBRACE: "{", token.COMMA: ",", token.PERIOD: ".", token.RPAREN: ")",
	token.RBRACK: "]", token.RBRACE: "}", token.SEMICOLON: ";", token.COLON: ":",
	token.TILDE: "~",
}

func spelling(tok token.Token) string {
	if name, ok := spellings[tok]; ok {
		return name
	}
	if name, ok := keywords[tok]; ok {
		return name
	}
	return fmt.Sprintf("token(%d)", int(tok))
}

func main() {
	var input strings.Builder
	var tokens []token.Token
	appendCase := func(value int) {
		tok := token.Token(value)
		if got, want := tok.IsKeyword(), keywords[tok] != ""; got != want {
			log.Fatalf("token %d: Go IsKeyword returned %t, want %t", value, got, want)
		}
		if got, want := tok.IsLiteral(), literal(tok); got != want {
			log.Fatalf("token %d: Go IsLiteral returned %t, want %t", value, got, want)
		}
		if got, want := tok.IsOperator(), operator(tok); got != want {
			log.Fatalf("token %d: Go IsOperator returned %t, want %t", value, got, want)
		}
		if got, want := tok.Precedence(), precedence(tok); got != want {
			log.Fatalf("token %d: Go Precedence returned %d, want %d", value, got, want)
		}
		if got, want := tok.String(), spelling(tok); got != want {
			log.Fatalf("token %d: Go String returned %q, want %q", value, got, want)
		}
		if got, want := token.Pos(value).IsValid(), value != 0; got != want {
			log.Fatalf("position %d: Go IsValid returned %t, want %t", value, got, want)
		}
		fmt.Fprintln(&input, value)
		tokens = append(tokens, tok)
	}

	for value := math.MinInt16; value <= math.MaxInt16; value++ {
		appendCase(value)
	}
	for _, value := range []int{math.MinInt, math.MinInt + 1, math.MaxInt - 1, math.MaxInt} {
		appendCase(value)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			appendCase(int(random.Uint64()))
		}
	}

	for i, got := range check.LeanRows("godiff-go-token-token-is-keyword", len(tokens), strings.NewReader(input.String())) {
		tok := tokens[i]
		want := fmt.Sprintf("%t %t %t %d %s %t", keywords[tok] != "", literal(tok), operator(tok), precedence(tok), spelling(tok), tok != 0)
		if got != want {
			log.Fatalf("token %d: Lean returned %q, want %q", int(tok), got, want)
		}
	}
	fmt.Printf("%d cases each for five Token methods and Pos.IsValid agreed in Go and Lean\n", len(tokens))
}
