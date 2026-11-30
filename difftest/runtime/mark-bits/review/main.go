package main

import (
	"bytes"
	"fmt"
	"log"
	"math"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/mark-bits/"
	if err := check.TestInPackage("runtime", "TestGoLeanMarkBitsIndependent",
		dir+"testdata/export_test.go", dir+"review/testdata/export_test.go", dir+"review/testdata/bits_test.go"); err != nil {
		log.Fatal(err)
	}
	rows := []struct {
		data, mask        uint8
		index             uint64
		want, alternative string
	}{
		{129, 6, 0, "false 135 135 129 0 12 1", "false 6 6 129 0 12 1"},
		{135, 6, 7, "true 135 135 129 0 12 8", "true 135 135 0 0 12 8"},
		{129, 128, math.MaxUint64, "true 129 129 1 1 1 0", "true 129 129 1 0 0 0"},
		{1, 129, 1 << 32, "true 129 129 0 0 2 4294967297", "false 129 129 0 1 1 1"},
		{255, 0, math.MaxUint64 - 1, "false 255 255 255 0 0 18446744073709551615", "true 255 255 255 0 0 18446744073709551615"},
		{64, 192, 8, "true 192 192 0 0 128 9", "false 192 192 0 1 1 9"},
	}
	var wire bytes.Buffer
	for _, r := range rows {
		fmt.Fprintln(&wire, r.data, r.mask, r.index)
	}
	for i, actual := range check.LeanRows("godiff-runtime-mark-bits", len(rows), &wire) {
		r := rows[i]
		if actual != r.want || actual == r.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, actual, r.want, r.alternative)
		}
	}
	log.Printf("%d exact Lean rows rejected %d alternative receipts", len(rows), len(rows))
}
