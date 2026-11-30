package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const wordCount = 1 << 16

func main() {
	var input, fixture strings.Builder
	want := make([]string, wordCount)
	for flags := range wordCount {
		fmt.Fprintln(&input, flags)
		fields := make([]string, 9)
		for bit := range fields {
			place := 1 << bit
			old := flags / place % 2
			newWord := flags + (1-old)*place
			fields[bit] = fmt.Sprintf("%d:%d", old, newWord)
		}
		want[flags] = strings.Join(fields, ",")
		fmt.Fprintln(&fixture, want[flags])
	}
	for i, got := range check.LeanRows("godiff-compiler-syntax-expr-flags", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("word %#x: Lean gave %q, want %q", i, got, want[i])
		}
	}
	f, err := os.CreateTemp("", "golean-syntax-expr-flags-*")
	must(err)
	defer os.Remove(f.Name())
	_, err = f.WriteString(fixture.String())
	must(err)
	must(f.Close())
	must(os.Setenv("GOLEAN_SYNTAX_EXPR_FLAGS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanSyntaxExprFlags", "difftest/cmd/compile/internal/syntax/expr-flags/testdata/flags_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
