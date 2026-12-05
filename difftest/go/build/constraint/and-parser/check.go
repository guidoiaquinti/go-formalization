package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Input, Want, Lookahead string
	Disjunction            bool
	WantParseExpr          string
}

func run() error {
	var wire bytes.Buffer
	var cases []testCase
	record := func(operands []int, lookahead string, spaces int, disjunction bool) {
		var input strings.Builder
		input.WriteString(strings.Repeat(" ", spaces))
		for i, operand := range operands {
			if operand == -2 {
				input.WriteString(" || ")
				continue
			}
			if i != 0 && operands[i-1] != -2 {
				input.WriteString(" && ")
			}
			if operand >= 0 {
				fmt.Fprint(&input, "a", operand)
			}
		}
		if lookahead != "" {
			input.WriteByte(' ')
			input.WriteString(lookahead)
		}
		mode := 0
		if disjunction {
			mode = 1
		}
		lookaheadCode := 0
		switch lookahead {
		case ")":
			lookaheadCode = 1
		case "a0":
			lookaheadCode = 2
		}
		fmt.Fprint(&wire, mode, " ", input.Len(), " ", lookaheadCode)
		for _, operand := range operands {
			fmt.Fprint(&wire, " ", operand)
		}
		fmt.Fprintln(&wire)
		cases = append(cases, testCase{Input: input.String(), Lookahead: lookahead, Disjunction: disjunction})
	}
	for _, operands := range [][]int{{0}, {0, 1}, {0, 1, 2}, {0, 1, 2, 3}} {
		for _, lookahead := range []string{"", "||", ")", "a0"} {
			record(operands, lookahead, 0, false)
		}
	}
	record([]int{-1}, "", 0, false)
	record([]int{0, -1}, "", 0, false)
	for _, operands := range [][]int{{0}, {0, -2, 1, -2, 2}, {0, -2, 1, 2, -2, 3}} {
		for _, lookahead := range []string{"", ")", "a0"} {
			record(operands, lookahead, 0, true)
		}
	}
	record([]int{-1}, "", 0, true)
	record([]int{0, -2, -1}, "", 0, true)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			operands := make([]int, 1+random.Intn(8))
			for j := range operands {
				operands[j] = random.Intn(256)
			}
			lookahead := []string{"", "||", ")", "a0"}[i%4]
			if i%5 == 0 {
				operands[len(operands)-1] = -1
				lookahead = ""
			}
			spaces := random.Intn(32)
			record(operands, lookahead, spaces, false)
			var mixed []int
			for j, operand := range operands {
				if j != 0 && (i+j)%3 != 0 {
					mixed = append(mixed, -2)
				}
				mixed = append(mixed, operand)
			}
			if lookahead == "||" {
				lookahead = ""
			}
			record(mixed, lookahead, spaces, true)
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-parse-and", len(cases), &wire) {
		cases[i].Want, cases[i].WantParseExpr, _ = strings.Cut(got, "#")
	}
	file, err := os.CreateTemp("", "golean-constraint-parse-and-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := gob.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_CONSTRAINT_PARSE_AND_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/go/build/constraint/and-parser/testdata/and_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanParseAnd", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean conjunction and disjunction parser cases matched\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
