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
	Exponent, Precision, Spare int
	Marker                     byte
	Digits, Prefix, Want       string
}

func wire(text string) string {
	out := make([]string, len(text))
	for i, b := range []byte(text) {
		out[i] = strconv.Itoa(int(b))
	}
	return strings.Join(out, ",")
}

func main() {
	rows := []struct {
		fixture
		sci, fixed string
	}{
		{fixture{-1, 4, 15, 'E', "15", "\x00\xff", ""}, "1.5000E-02", "0.0150"},
		{fixture{3, 2, 0, 'e', "", "", ""}, "0.00e+00", "000.00"},
		{fixture{2, 0, 7, 'e', "795", "=", ""}, "7e+01", "79"},
		{fixture{128, 1, 0, 'E', "9", "\xfe", ""}, "9.0E+127", "9" + strings.Repeat("0", 127) + ".0"},
		{fixture{-128, -2, 2, 'e', "31", "", ""}, "3e-129", "0"},
		{fixture{1, 2, 3, 'e', "7", "::", ""}, "7.00e+00", "7.00"},
	}
	f, err := os.CreateTemp("", "golean-review-float-decimal-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for i := range rows {
		r := &rows[i]
		r.Want = wire(r.Prefix+r.sci) + "|" + wire(r.Prefix+r.fixed)
		must(enc.Encode(r.fixture))
		fmt.Fprint(&input, r.Exponent, " ", r.Precision, " ", r.Marker, " ", len(r.Prefix))
		for _, b := range []byte(r.Prefix + r.Digits) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_FMT_DECIMAL", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatFmtDecimal", "difftest/math/big/float-fmt-decimal/testdata/fmt_test.go"))
	var counts [2]int
	for i, got := range check.LeanRows("godiff-math-big-float-fmt-decimal", len(rows), &input) {
		fields, want := strings.Split(got, "|"), strings.Split(rows[i].Want, "|")
		if len(fields) != len(counts) {
			log.Fatalf("row %d got %d outputs", i+1, len(fields))
		}
		for j := range fields {
			if fields[j] != want[j] {
				counts[j]++
				fmt.Printf("row %d output %d: got %s, want %s\n", i+1, j+1, fields[j], want[j])
			}
		}
	}
	fmt.Printf("%d literal formatting fixtures, mismatches %v\n", len(rows), counts)
	if counts != [2]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
