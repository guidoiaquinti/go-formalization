package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	witnesses := []struct {
		value      token.Token
		spelling   string
		precedence int
	}{
		{-1, "token(-1)", 0},
		{token.IDENT - 1, "token(3)", 0},
		{token.EOF, "EOF", 0},
		{token.IDENT, "IDENT", 0},
		{token.LOR, "||", 1},
		{token.LAND, "&&", 2},
		{token.NEQ, "!=", 3},
		{token.ADD, "+", 4},
		{token.AND_NOT, "&^", 5},
		{token.ARROW, "<-", 0},
		{token.ADD_ASSIGN, "+=", 0},
		{token.RETURN, "return", 0},
		{token.VAR + 1, "token(86)", 0},
		{token.TILDE, "~", 0},
		{token.TILDE + 1, "token(89)", 0},
		{token.OR, "|", 4},
		{token.AND, "&", 5},
		{token.SHL, "<<", 5},
		{token.MUL_ASSIGN, "*=", 0},
		{token.AND_NOT_ASSIGN, "&^=", 0},
		{math.MinInt, fmt.Sprintf("token(%d)", math.MinInt), 0},
		{math.MaxInt, fmt.Sprintf("token(%d)", math.MaxInt), 0},
	}
	var input strings.Builder
	for _, w := range witnesses {
		fmt.Fprintln(&input, int(w.value))
		if text, precedence := w.value.String(), w.value.Precedence(); text != w.spelling || precedence != w.precedence {
			log.Fatalf("token %d: Go yielded %q and %d, want %q and %d", w.value, text, precedence, w.spelling, w.precedence)
		}
	}
	wrongSpelling, flatPrecedence := 0, 0
	for _, w := range witnesses {
		name := w.value.String()
		if w.value == token.SHL {
			name = "<"
		}
		if name != w.spelling {
			wrongSpelling++
		}
		level := w.value.Precedence()
		if level > 0 {
			level = 1
		}
		if level != w.precedence {
			flatPrecedence++
		}
	}
	if wrongSpelling != 1 || flatPrecedence != 7 {
		log.Fatalf("mutation mismatches: spelling %d, precedence %d", wrongSpelling, flatPrecedence)
	}
	for i, row := range check.LeanRows("godiff-go-token-token-is-keyword", len(witnesses), strings.NewReader(input.String())) {
		fields := strings.Fields(row)
		w := witnesses[i]
		if len(fields) != 6 || fields[3] != fmt.Sprint(w.precedence) || fields[4] != w.spelling {
			log.Fatalf("token %d: Lean row %q, want spelling %q and precedence %d", w.value, row, w.spelling, w.precedence)
		}
	}
	fmt.Printf("Go and Lean passed %d token spelling and precedence controls.\n", len(witnesses))
}
