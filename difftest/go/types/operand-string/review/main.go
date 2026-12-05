package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func bytesAsDecimal(value string) string {
	rows := make([]string, len(value))
	for i := range len(value) {
		rows[i] = strconv.Itoa(int(value[i]))
	}
	return strings.Join(rows, ",")
}

func main() {
	const fixture = "difftest/go/types/operand-string/review/testdata/review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewOperandString", fixture); err != nil {
		log.Fatal(err)
	}
	const rows = "7 0 2 0 0 0 0 0 0 0\n5 0 2 0 3 98 97 100 0 0 0 0 0\n3 0 3 0 0 0 0 5 91 93 105 110 116 0 0\n"
	want := []string{"value with invalid type", "bad (variable with invalid type)", "[]int (type)"}
	for i, got := range check.LeanRows("godiff-go-types-operand-string", len(want), strings.NewReader(rows)) {
		if got != bytesAsDecimal(want[i]) {
			log.Fatalf("operand control %d: got %q, want %q as decimal bytes", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed invalid type and fallback expression controls")
}
