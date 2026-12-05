package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/qualified-operand-string/review/testdata/review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewQualifiedOperandString", fixture); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var want []string
	for _, row := range []struct {
		mode                                                   int
		expr, typ, description, bound, qualified, qbound, want string
	}{
		{7, "x", "example.test/p.Key", "int ", "", "visible.Key", "", "x (value of int type visible.Key)"},
		{3, "", "example.test/p.Key", "int ", "", "visible.Key", "", "visible.Key (type)"},
		{3, "x", "example.test/p.Key", "int ", "", "visible.Key", "", "x (type)"},
		{7, "", "T", "", "example.test/p.Limit", "T", "visible.Limit", "value of type T constrained by visible.Limit"},
	} {
		fmt.Fprintf(&input, "%d 0 3 0 1", row.mode)
		for _, field := range []string{row.expr, "", "", row.typ, row.description, row.bound, row.qualified, row.qbound} {
			runes := []rune(field)
			fmt.Fprintf(&input, " %d", len(runes))
			for _, r := range runes {
				fmt.Fprintf(&input, " %d", r)
			}
		}
		fmt.Fprintln(&input)
		encoded := make([]string, len(row.want))
		for i := range len(row.want) {
			encoded[i] = strconv.Itoa(int(row.want[i]))
		}
		want = append(want, strings.Join(encoded, ","))
	}
	for i, got := range check.LeanRows("godiff-go-types-qualified-operand-string", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("qualified operand control %d: got %q, want %q as decimal bytes", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed qualifier spelling and suppression controls")
}
