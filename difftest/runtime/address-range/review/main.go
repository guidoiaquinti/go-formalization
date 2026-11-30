package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	X, Y, Z uint64
	Want    string
	Offset  uint64
}

const amd64Offset uint64 = 0xffff800000000000

func main() {
	rows := []struct {
		fixture
		field       int
		alternative string
	}{
		{fixture{math.MaxUint64, 0, 1, "0 18446744073709551614 18446744073709551615 false false false 18446744073709551615 0 false", 0}, 0, "18446744073709551615"},
		{fixture{0, 1, 1, "1 18446744073709551615 18446744073709551615 true true false 0 1 false", 0}, 1, "0"},
		{fixture{8, 8, 8, "16 0 0 false true true 8 0 false", 0}, 4, "false"},
		{fixture{2, 5, 2, "4 0 18446744073709551613 true true false 2 3 true", 0}, 2, "3"},
		{fixture{2, 5, 5, "7 18446744073709551613 18446744073709551613 true true false 2 3 false", 0}, 8, "true"},
		{fixture{5, 2, 4, "9 1 3 false false false 5 0 false", 0}, 7, "18446744073709551613"},
		{fixture{0, 1 << 63, 0, "0 0 9223372036854775808 true true false 0 9223372036854775808 true", 0}, 3, "false"},
		{fixture{1 << 63, 1<<63 + 1, 1 << 63, "0 0 18446744073709551615 true true false 9223372036854775808 1 true", 0}, 6, "0"},
		{fixture{8, 8, 0, "8 8 0 false true true 8 0 false", 0}, 5, "false"},
		{fixture{8, 7, 8, "16 0 1 true true false 8 18446744073709551615 true", 8}, 3, "false"},
		{fixture{7, 8, 0, "7 7 18446744073709551615 false false false 7 0 false", 8}, 4, "true"},
		{fixture{math.MaxUint64, 0, math.MaxUint64, "18446744073709551614 0 18446744073709551615 true true false 18446744073709551615 1 true", 8}, 8, "false"},
		{fixture{amd64Offset, amd64Offset - 1, amd64Offset, "18446462598732840960 0 1 true true false 18446603336221196288 18446744073709551615 true", amd64Offset}, 3, "false"},
		{fixture{amd64Offset - 1, amd64Offset, amd64Offset - 1, "18446462598732840958 0 18446744073709551615 false false false 18446603336221196287 0 false", amd64Offset}, 7, "1"},
		{fixture{amd64Offset, amd64Offset + 1, amd64Offset + 1, "18446462598732840961 18446744073709551615 18446744073709551615 true true false 18446603336221196288 1 false", amd64Offset}, 8, "true"},
	}
	f, err := os.CreateTemp("", "golean-address-range-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	var nativeOffset uint64
	if runtime.GOARCH == "amd64" {
		nativeOffset = amd64Offset
	}
	nativeRows := 0
	for _, row := range rows {
		if row.Offset == nativeOffset {
			must(enc.Encode(row.fixture))
			nativeRows++
		}
		fmt.Fprintln(&input, row.Offset, row.X, row.Y, row.Z)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_ADDRESS_RANGE_REVIEW", f.Name()))
	const dir = "difftest/runtime/address-range/"
	must(check.TestInPackage("runtime", "TestGoLeanAddressRangeIndependent", dir+"testdata/export_test.go", dir+"review/testdata/address_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-address-range", len(rows), &input) {
		row := rows[i]
		if got != row.Want || strings.Fields(got)[row.field] == row.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative field %d=%q", i, got, row.Want, row.field, row.alternative)
		}
	}
	log.Printf("%d native literal cases and %d Lean literal cases rejected %d alternatives", nativeRows, len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
