package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type operand struct {
	Tag  int
	N, D string
	Exp  int
}

type fixture struct {
	Op   int
	X, Y operand
	Want string
}

func main() {
	const (
		add       = 0
		sub       = 1
		mul       = 2
		quo       = 3
		forceQuo  = 4
		rem       = 5
		andNot    = 9
		land      = 10
		invalidOp = 12
	)
	invalid := operand{0, "0", "1", 0}
	unknown := operand{1, "0", "1", 0}
	falseValue, trueValue := operand{2, "0", "1", 0}, operand{2, "1", "1", 0}
	leftText, rightText := operand{3, "65280", "2", 0}, operand{3, "128", "2", 0}
	minimum := small("-9223372036854775808")
	negativeOne := small("-1")
	wideNegativeOne := operand{5, "-1", "1", 0}
	oneThird := operand{6, "1", "3", 0}
	half := operand{7, "1", "1", -1}
	negativeZero := operand{8, "-1", "0", 0}
	imaginary := operand{9, "2", "3", 0}
	cases := []struct {
		name string
		fixture
		mutation string
	}{
		{"native quotient wrap", fixture{forceQuo, minimum, negativeOne, "small:-9223372036854775808"}, "wide:9223372036854775808"},
		{"wide operand quotient", fixture{forceQuo, minimum, wideNegativeOne, "wide:9223372036854775808"}, "small:-9223372036854775808"},
		{"integer slash returns rational", fixture{quo, small("-7"), small("3"), "rat:-7/3"}, "small:-2"},
		{"remainder follows dividend", fixture{rem, small("-7"), small("3"), "small:-1"}, "small:2"},
		{"signed bit clear", fixture{andNot, small("-1"), small("5"), "small:-6"}, "small:5"},
		{"rational promotion retains order", fixture{sub, oneThird, small("2"), "rat:-5/3"}, "rat:5/3"},
		{"float promotion", fixture{add, half, small("1"), "float:0x.cp+1"}, "rat:3/2"},
		{"canonical floating zero", fixture{mul, negativeZero, half, "float:0"}, "float:-0"},
		{"logical conjunction", fixture{land, trueValue, falseValue, "bool:false"}, "bool:true"},
		{"raw concatenation", fixture{add, leftText, rightText, "text:0,255,128,0"}, "text:0,239,191,189,239,191,189,0"},
		{"complex product cross terms", fixture{mul, imaginary, operand{9, "5", "-7", 0}, "complex(small:31,small:1)"}, "complex(small:10,small:-21)"},
		{"complex quotient cross terms", fixture{quo, imaginary, operand{9, "1", "-2", 0}, "complex(rat:-4/5,rat:7/5)"}, "complex(rat:-4/5,rat:-7/5)"},
		{"complex zero divisor", fixture{quo, imaginary, operand{9, "0", "0", 0}, "panic"}, "unknown"},
		{"unknown precedes operator handling", fixture{invalidOp, small("1"), unknown, "unknown"}, "panic"},
		{"invalid carrier precedes unknown", fixture{add, invalid, unknown, "panic"}, "unknown"},
		{"same-rank boolean/string mismatch", fixture{land, trueValue, leftText, "panic"}, "bool:true"},
	}

	file, err := os.CreateTemp("", "golean-binary-op-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		writeRow(&input, c.fixture)
		must(encoder.Encode(c.fixture))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_BINARY_OP", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanBinaryOp", "difftest/go/constant/binary-op/testdata/binary_op_test.go"))

	rows := check.LeanRows("godiff-go-constant-binary-op", len(cases), &input)
	for i, c := range cases {
		if rows[i] != c.Want {
			log.Fatalf("%s: Lean returned %q, want %q", c.name, rows[i], c.Want)
		}
		if rows[i] == c.mutation {
			log.Fatalf("%s mutation survived with %q", c.name, rows[i])
		}
	}
	// Replay plausible dispatch mistakes through the same executable. Each
	// expectation is tied to the original fixture before comparing outputs.
	dispatchMutations := []struct {
		index int
		fault fixture
	}{
		{0, fixture{forceQuo, minimum, wideNegativeOne, ""}},
		{1, fixture{forceQuo, minimum, negativeOne, ""}},
		{2, fixture{forceQuo, small("-7"), small("3"), ""}},
		{5, fixture{sub, small("2"), oneThird, ""}},
		{6, fixture{add, operand{6, "1", "2", 0}, small("1"), ""}},
		{13, fixture{invalidOp, small("1"), small("0"), ""}},
	}
	input.Reset()
	for _, m := range dispatchMutations {
		writeRow(&input, m.fault)
	}
	for i, result := range check.LeanRows("godiff-go-constant-binary-op", len(dispatchMutations), &input) {
		c := cases[dispatchMutations[i].index]
		if result != c.mutation || result == c.Want {
			log.Fatalf("%s altered dispatch returned %q, want mutant %q", c.name, result, c.mutation)
		}
	}
	fmt.Printf("%d independent BinaryOp fixtures match pinned Go and Lean, distinguish %d counterfactual results and reject %d replayed dispatch mutations.\n", len(cases), len(cases), len(dispatchMutations))
}

func writeRow(w *bytes.Buffer, c fixture) {
	fmt.Fprintln(w, c.Op, c.X.Tag, c.X.N, c.X.D, c.X.Exp, c.Y.Tag, c.Y.N, c.Y.D, c.Y.Exp)
}

func small(value string) operand { return operand{4, value, "1", 0} }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
