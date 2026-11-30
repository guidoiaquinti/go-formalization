package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type operand struct {
	Mantissa string
	Exponent int32
}

type fixture struct {
	X, Y                                 operand
	Operation, Negative, Precision, Mode int
	Want                                 string
}

func fixtureRows() []fixture {
	const top = "9223372036854775808"
	const threeQuarters = "13835058055282163712"
	one, half := operand{top, 1}, operand{top, 0}
	large := operand{top, 2147483647}
	small := operand{top, -2147483648}
	return []fixture{
		{one, half, 0, 1, 2, 0, "1:1:1:0:" + threeQuarters},
		{one, half, 1, 1, 2, 0, "1:1:0:0:" + top},
		{one, one, 1, 1, 2, 0, "0:0:-17:0"},
		{large, large, 0, 0, 2, 0, "2:0:-17:1"},
		{large, large, 2, 1, 2, 0, "2:1:-17:-1"},
		{small, small, 2, 0, 2, 0, "0:0:-17:-1"},
		{operand{"9223372036854775809", -2147483648}, small, 1, 1, 2, 0, "0:1:-17:1"},
		{one, half, 3, 1, 2, 0, "1:1:2:0:" + top},
		{operand{"11529215046068469759", 64}, operand{"18446744073709551614", 63}, 3, 0, 2, 0, "1:0:1:1:" + threeQuarters},
		{operand{threeQuarters, 1}, half, 3, 0, 2, 0, "1:0:2:0:" + threeQuarters},
	}
}

func main() {
	if strconv.IntSize != 64 {
		log.Fatal("literal inputs use the 64-bit word profile")
	}
	rows := fixtureRows()
	f, err := os.CreateTemp("", "golean-review-float-magnitude-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprintln(&input, 64, r.Negative, r.Precision, r.Mode, -17, r.X.Mantissa, 1, r.X.Exponent, r.Y.Mantissa, 1, r.Y.Exponent)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_REVIEW_FLOAT_UNSIGNED", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanReviewFloatUnsigned", "difftest/math/big/float-unsigned/review/testdata/review_test.go"))
	var counts [4]int
	for i, row := range check.LeanRows("godiff-math-big-float-unsigned", len(rows), &input) {
		fixture := rows[i]
		outputs := strings.Split(row, "|")
		if len(outputs) != 4 {
			log.Fatalf("row %d has %d outputs", i, len(outputs))
		}
		fields := strings.Split(outputs[fixture.Operation], ":")
		if len(fields) != 6 {
			log.Fatalf("row %d operation %d has %d fields", i, fixture.Operation, len(fields))
		}
		got := strings.Join(fields[:4], ":")
		if fields[0] == "1" {
			got += ":" + fields[5]
		}
		if got != fixture.Want {
			counts[fixture.Operation]++
			fmt.Printf("row %d operation %d: got %s, want %s\n", i+1, fixture.Operation, got, fixture.Want)
		}
	}
	fmt.Printf("%d literal Float magnitude fixtures, mismatches %v\n", len(rows), counts)
	if counts != [4]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
