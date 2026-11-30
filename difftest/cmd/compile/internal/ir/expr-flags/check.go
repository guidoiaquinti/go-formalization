package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	for i, row := range check.LeanRows("godiff-compiler-ir-expr-flags", 512, nil) {
		word, replacement := i/2, i%2
		var want []string
		for bit := range 5 {
			weight := 1 << bit
			previous := word / weight % 2
			after := word + (replacement-previous)*weight
			want = append(want, fmt.Sprintf("%t:%d", previous != 0, after))
		}
		want = append(want, strconv.Itoa(word+1-word%2))
		if row != strings.Join(want, " ") {
			log.Fatalf("word %d, replacement %d: Lean = %q, want %q", word, replacement, row, want)
		}
	}
	const fixture = "difftest/cmd/compile/internal/ir/expr-flags/testdata/flags_test.go"
	if err := check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanExpressionFlags", fixture); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Compiler expression flags: all 512 word and replacement pairs match.")
}
