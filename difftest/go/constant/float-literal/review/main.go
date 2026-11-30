package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Tag, Zero     int
	Literal, Want string
}

func main() {
	positive := new(big.Int).Lsh(big.NewInt(1), 4094)
	denominator := new(big.Int).Lsh(big.NewInt(1), 4096)
	fixtures := []struct {
		row
		payload []int
		mutant  string
	}{
		{row{0, 0, "1p4094", "rat:" + positive.String() + "/1"}, nil, "float:0x.8p+4095:512"},
		{row{0, 0, "1p4095", "float:0x.8p+4096:512"}, nil, "rat:" + new(big.Int).Lsh(big.NewInt(1), 4095).String() + "/1"},
		{row{0, 0, "1p-4096", "rat:1/" + denominator.String()}, nil, "float:0x.8p-4095:512"},
		{row{0, 0, "1p-4097", "float:0x.8p-4096:512"}, nil, "rat:1/" + new(big.Int).Lsh(big.NewInt(1), 4097).String()},
		{row{0, 0, "-0p4097", "rat:0/1"}, nil, "float:-0:512"},
		{row{0, 0, "-Inf", "unknown"}, nil, "nil"},
		{row{0, 0, "1/2", "nil"}, nil, "rat:1/2"},
		{row{1, 0, "9223372036854775808", "wide:9223372036854775808"}, nil, "unknown"},
		{row{1, 0, "08", "unknown"}, nil, "small:8"},
		{row{2, 0, "1/2", "unknown"}, nil, "nil"},
		{row{3, 0, "1.25i", "complex:small:0:rat:5/4"}, nil, "rat:5/4"},
		{row{3, 0, "1.25j", "unknown"}, nil, "complex:small:0:rat:5/4"},
		{row{3, 0, "Infi", "unknown"}, nil, "complex:small:0:unknown"},
		{row{4, 0, "'ab'", "small:97"}, []int{97}, "unknown"},
		{row{4, 0, "axa", "small:120"}, []int{120}, "unknown"},
		{row{5, 0, "\"\\xff\"", "string:255"}, []int{1, 255}, "string:239,191,189"},
		{row{6, 0, "x", "panic:IDENT is not a valid token"}, nil, "unknown"},
		{row{6, 2, "x", "panic:MakeFromLiteral called with non-zero last argument"}, nil, "panic:IDENT is not a valid token"},
	}
	var input bytes.Buffer
	for _, f := range fixtures {
		fmt.Fprint(&input, f.Tag, " ", f.Zero, " ", len(f.Literal))
		for _, b := range []byte(f.Literal) {
			fmt.Fprint(&input, " ", b)
		}
		for _, field := range f.payload {
			fmt.Fprint(&input, " ", field)
		}
		fmt.Fprintln(&input)
	}
	file, err := os.CreateTemp("", "golean-float-literal-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for i, got := range check.LeanRows("godiff-go-constant-float-literal", len(fixtures), &input) {
		f := fixtures[i]
		if strings.TrimSpace(got) != f.Want {
			log.Fatalf("row %d for %q: Lean got %q, want %q", i, f.Literal, got, f.Want)
		}
		if got == f.mutant {
			log.Fatalf("row %d for %q admitted %q", i, f.Literal, f.mutant)
		}
		must(encoder.Encode(f.row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_FLOAT_LITERAL", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanFloatLiteral",
		"difftest/go/constant/float-literal/testdata/literal_test.go"))
	fmt.Printf("%d independent literal fixtures passed against Lean and pinned Go\n", len(fixtures))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
