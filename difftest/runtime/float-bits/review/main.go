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

type fixture struct {
	X, Y uint64
	Want string
}

func main() {
	const qnan = uint64(0x7ff8000000000000)
	const snan = uint64(0x7ff0000000000042)
	const negZero = uint64(0x8000000000000000)
	rows := []struct {
		x, y uint64
		want [4]uint64
	}{
		{negZero, 0, [4]uint64{negZero, negZero, 0, 0}},
		{snan, negZero, [4]uint64{snan, snan, snan, negZero | snan}},
		{negZero | snan, 0, [4]uint64{negZero | snan, negZero | snan, snan, snan}},
		{1, negZero | qnan, [4]uint64{1, 1, 1, negZero | 1}},
		{0x7ff0000000000000, negZero, [4]uint64{0x7ff0000000000000, 0x7ff0000000000000, 0x7ff0000000000000, 0xfff0000000000000}},
	}
	file, err := os.CreateTemp("", "golean-runtime-float-bits-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	var input bytes.Buffer
	var expected []string
	for _, row := range rows {
		fmt.Fprintln(&input, row.x, row.y)
		want := fmt.Sprintf("%d|%d|%d|%d", row.want[0], row.want[1], row.want[2], row.want[3])
		expected = append(expected, want)
		must(encoder.Encode(fixture{row.x, row.y, want}))
	}
	must(file.Close())
	observed := check.LeanRows("godiff-runtime-float-bits", len(rows), &input)
	for i, got := range observed {
		if got != expected[i] {
			log.Fatalf("row %d: Lean got %q, want %q", i, got, expected[i])
		}
	}
	mutants := []struct {
		row, column int
		word        uint64
	}{
		{0, 0, 0},              // numeric conversion discards the zero sign
		{1, 1, qnan},           // canonicalize signaling NaN on construction
		{2, 2, qnan},           // clear the sign and quiet or replace the payload
		{2, 2, negZero | snan}, // conditional negate misses negative NaNs
		{3, 3, 1},              // test y < 0 instead of using its sign bit
		{1, 3, negZero | qnan}, // canonicalize a NaN magnitude during sign transfer
	}
	for _, m := range mutants {
		if strings.Split(observed[m.row], "|")[m.column] == strconv.FormatUint(m.word, 10) {
			log.Fatalf("row %d column %d accepted mutated storage %#x", m.row, m.column, m.word)
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_FLOAT_BITS", file.Name()))
	const data = "difftest/runtime/float-bits/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanFloatBits", data+"export_test.go", data+"floatbits_test.go"))
	fmt.Printf("Runtime float storage: %d paired pinned Go and Lean fixtures rejected %d altered outputs\n", len(rows), len(mutants))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
