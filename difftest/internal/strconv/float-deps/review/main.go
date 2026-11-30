package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	cases := []struct {
		word     uint64
		narrow   uint32
		sign     int
		nan      bool
		infinity uint64
	}{
		{0x8000000000000000, 0x80000000, 0, false, 0x7ff0000000000000},
		{0x7ff0000000000001, 0x7f800001, -1, true, 0xfff0000000000000},
		{0xfff80000000000df, 0xffc000df, math.MinInt, true, 0xfff0000000000000},
		{0xfff0000000000000, 0xff800000, math.MaxInt, false, 0x7ff0000000000000},
		{0x7fefffffffffffff, 0x7f7fffff, 1, false, 0x7ff0000000000000},
	}
	f, err := os.CreateTemp("", "strconv-float-review-*")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	var expected []string
	for _, c := range cases {
		want := fmt.Sprintf("%d %d %d %d %t %d %d", c.word, c.narrow, c.word, c.narrow,
			c.nan, c.infinity, uint64(0x7ff8000000000001))
		fmt.Fprintln(&input, c.word, c.narrow, c.sign)
		_, err := fmt.Fprintln(f, c.word, c.narrow, c.sign, want)
		must(err)
		expected = append(expected, want)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_STRCONV_FLOAT_DEPS_ROWS", f.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanFloatDeps",
		"difftest/internal/strconv/float-deps/testdata/bridge_test.go",
		"difftest/internal/strconv/float-deps/testdata/float_deps_test.go"))
	rows := check.LeanRows("godiff-internal-strconv-float-deps", len(cases), &input)
	for i, row := range rows {
		if row != expected[i] {
			log.Fatalf("row %d: got %q, want %q", i, row, expected[i])
		}
	}
	for _, m := range []struct {
		row, column int
		wrong       string
	}{
		{1, 0, strconv.FormatUint(0x7ff8000000000001, 10)},
		{1, 1, strconv.FormatUint(0x7fc00001, 10)},
		{2, 2, strconv.FormatUint(0x7ff80000000000df, 10)},
		{0, 3, "0"},
		{3, 4, "true"},
		{0, 5, strconv.FormatUint(0xfff0000000000000, 10)},
		{0, 6, strconv.FormatUint(0x7ff8000000000000, 10)},
	} {
		if strings.Fields(rows[m.row])[m.column] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.column)
		}
	}
	fmt.Println("Five literal native and Lean fixtures reject seven incorrect results.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
