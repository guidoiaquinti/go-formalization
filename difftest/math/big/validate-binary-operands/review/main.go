package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const want = "validateBinaryOperands called but debugFloat is not set"
	cases := []struct {
		x, y    int
		altered string
	}{
		{0, 2, "nil pointer dereference"},
		{2, 5, "empty mantissa for y"},
		{5, 0, "empty mantissa for x"},
		{2, 3, ""},
	}
	file, err := os.CreateTemp("", "golean-float-operand-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(struct {
			X, Y int
			Want string
		}{c.x, c.y, want}))
		fmt.Fprintln(&input, c.x, c.y)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_VALIDATE_BINARY_OPERANDS", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanValidateBinaryOperands",
		"difftest/math/big/validate-binary-operands/testdata/operands_test.go"))
	for i, got := range check.LeanRows("godiff-math-big-validate-binary-operands", len(cases), strings.NewReader(input.String())) {
		if got != want || got == cases[i].altered {
			log.Fatalf("case %d: got %q, want %q", i, got, want)
		}
	}
	log.Printf("%d independent validator cases rejected %d alternate results", len(cases), len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
