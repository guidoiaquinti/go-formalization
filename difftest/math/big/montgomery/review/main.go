package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Words         int
	X, Y, M, Want string
	K             uint64
}

func main() {
	if strconv.IntSize != 64 {
		log.Fatal("literal controls require 64-bit words")
	}
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{0, "0", "0", "0", "0", 0}, "1"},
		// Valid reduced inputs that keep an above-modulus carry-free output.
		{fixture{1, "9223372036854775790", "9223372036854775790", "9223372036854775809", "13835058055282163533", 9223372036854775807}, "4611686018427387724"},
		// Carry triggers subtraction from the wrapped low word.
		{fixture{1, "18446744073709551614", "18446744073709551614", "18446744073709551615", "1", 1}, "0"},
		{fixture{2, "340282366920938463463374607431768211454", "340282366920938463463374607431768211454", "340282366920938463463374607431768211455", "1", 1}, "0"},
		// Deliberately non-inverse multiplier and leading zero words.
		{fixture{2, "18446744073709551633", "18446744073709551616", "55340232221128654849", "256", 5}, "0"},
		{fixture{2, "340282366920938463463374607431768211454", "340282366920938463463374607431768211455", "18446744073709551615", "340282366920938463444927863358058659841", 18446744073709551615}, "0"},
		{fixture{1, "18446744073709551615", "18446744073709551615", "0", "18446744073709551614", 55}, "18446744073709551615"},
	}
	f, err := os.CreateTemp("", "go-lean-montgomery-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, 64, c.Words, c.X, c.Y, c.M, c.K)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-montgomery", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("literal %d: Lean %q, want %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_MONTGOMERY", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanMontgomery", "difftest/math/big/montgomery/testdata/montgomery_test.go"))
	fmt.Printf("passed %d literal Montgomery observations and rejected %d altered results\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
