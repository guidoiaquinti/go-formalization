package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type operandPair struct {
	X, Y int
	Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-validate-binary-operands-*.gob")
	must(err)
	defer os.Remove(file.Name())
	var input bytes.Buffer
	var cases []operandPair
	for x := range 7 {
		for y := range 7 {
			fmt.Fprintln(&input, x, y)
			cases = append(cases, operandPair{X: x, Y: y})
		}
	}
	enc := gob.NewEncoder(file)
	for i, result := range check.LeanRows("godiff-math-big-validate-binary-operands", len(cases), &input) {
		cases[i].Want = result
		must(enc.Encode(cases[i]))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_VALIDATE_BINARY_OPERANDS", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanValidateBinaryOperands", "difftest/math/big/validate-binary-operands/testdata/operands_test.go"))
	fmt.Printf("%d exhaustive operand-shape pairs\n", len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
