package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const casesEnv = "GOLEAN_TEMPLATE_PARSE_RUNES"

func cases(seeds []uint64) []rune {
	values := []rune{
		math.MinInt32, -2, -1, 0x100, 0x1c5, 0x301, 0x65f, 0x660, 0x669, 0x66a,
		0x1680, 0x2028, 0x3000, 0xd7ff, 0xd800, 0xdfff, 0xe000, 0xfffd, 0xffff,
		0x10000, 0x10400, 0x104a0, 0x1f600, unicode.MaxRune, unicode.MaxRune + 1, math.MaxInt32,
	}
	for value := range 256 {
		values = append(values, rune(value))
	}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 10000 {
			values = append(values, random.Int32N(unicode.MaxRune+1), int32(random.Uint32()))
		}
	}
	return values
}

func expected(r rune) string {
	space := false
	switch r {
	case ' ', '\t', '\r', '\n':
		space = true
	}
	alphaNumeric := r == '_' || unicode.In(r, unicode.L, unicode.Nd)
	return fmt.Sprintf("%t %t", space, alphaNumeric)
}

func compare() error {
	seeds := []uint64{17, 103, 2027}
	values := cases(seeds)
	var input, goCases strings.Builder
	for _, r := range values {
		fmt.Fprintln(&input, r)
		fmt.Fprintln(&goCases, r, expected(r))
	}

	dir, err := os.MkdirTemp("", "golean-template-parse-runes-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "runes")
	if err := os.WriteFile(path, []byte(goCases.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/text/template/parse/rune-classification/testdata/classification_test.go"
	if err := check.TestInPackage("text/template/parse", "TestGoLeanRuneClassification", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-text-template-parse-rune-classification", len(values), strings.NewReader(input.String())) {
		r := values[i]
		if want := expected(r); got != want {
			return fmt.Errorf("rune %d: Lean returned %q, want %q", r, got, want)
		}
	}
	fmt.Printf("text/template/parse: %s (%s/%s) and Lean agree on %d signed rune inputs (PCG seeds %v, stream 0)\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, len(values), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
