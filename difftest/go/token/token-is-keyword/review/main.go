package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type classes struct{ keyword, literal, operator bool }

func (c classes) wire() string {
	return fmt.Sprintf("%t %t %t", c.keyword, c.literal, c.operator)
}

func main() {
	witnesses := []struct {
		value token.Token
		want  classes
	}{
		{-1, classes{}},
		{token.IDENT - 1, classes{}},
		{token.IDENT, classes{literal: true}},
		{token.STRING, classes{literal: true}},
		{token.STRING + 1, classes{}},
		{token.ADD - 1, classes{}},
		{token.ADD, classes{operator: true}},
		{token.COLON, classes{operator: true}},
		{token.COLON + 1, classes{}},
		{token.BREAK - 1, classes{}},
		{token.BREAK, classes{keyword: true}},
		{token.VAR, classes{keyword: true}},
		{token.VAR + 1, classes{}},
		{token.TILDE - 1, classes{}},
		{token.TILDE, classes{operator: true}},
		{token.TILDE + 1, classes{}},
		{token.FALLTHROUGH, classes{keyword: true}},
		{token.FLOAT, classes{literal: true}},
		{token.AND_NOT_ASSIGN, classes{operator: true}},
		{math.MinInt, classes{}},
		{math.MaxInt, classes{}},
	}
	var input strings.Builder
	for _, w := range witnesses {
		fmt.Fprintln(&input, int(w.value))
		got := classes{w.value.IsKeyword(), w.value.IsLiteral(), w.value.IsOperator()}
		if got != w.want {
			log.Fatalf("token %d: Go classes %s, want %s", w.value, got.wire(), w.want.wire())
		}
	}
	mutants := []struct {
		name string
		read func(token.Token) classes
	}{
		{"include keyword sentinel", func(value token.Token) classes {
			return classes{value.IsKeyword() || value == token.BREAK-1, value.IsLiteral(), value.IsOperator()}
		}},
		{"exclude identifier", func(value token.Token) classes {
			return classes{value.IsKeyword(), value.IsLiteral() && value != token.IDENT, value.IsOperator()}
		}},
		{"exclude tilde", func(value token.Token) classes {
			return classes{value.IsKeyword(), value.IsLiteral(), value.IsOperator() && value != token.TILDE}
		}},
	}
	for _, mutant := range mutants {
		failures := 0
		for _, w := range witnesses {
			if mutant.read(w.value) != w.want {
				failures++
			}
		}
		if failures != 1 {
			log.Fatalf("%s: %d mismatches, want 1", mutant.name, failures)
		}
	}
	for i, row := range check.LeanRows("godiff-go-token-token-is-keyword", len(witnesses), strings.NewReader(input.String())) {
		fields := strings.Fields(row)
		w := witnesses[i]
		if len(fields) != 6 || strings.Join(fields[:3], " ") != w.want.wire() {
			log.Fatalf("token %d: Lean row %q, want classes %s", w.value, row, w.want.wire())
		}
	}
	fmt.Printf("Go and Lean passed %d token classification controls.\n", len(witnesses))
}
