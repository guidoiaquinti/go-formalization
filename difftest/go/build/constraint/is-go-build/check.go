package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"go/build/constraint"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const marker = "//go:build"

func reference(line string) (string, bool) {
	suffix, found := strings.CutPrefix(strings.TrimSuffix(line, "\n"), marker)
	if !found || strings.ContainsRune(suffix, '\n') {
		return "", false
	}
	first, _ := utf8.DecodeRuneInString(suffix)
	if suffix != "" && !unicode.IsSpace(first) {
		return "", false
	}
	return strings.TrimFunc(suffix, unicode.IsSpace), true
}

func run() error {
	type fixture struct {
		Line, Expr string
		OK         bool
	}
	var cases []fixture
	var wire bytes.Buffer
	var expected []string
	record := func(line string) {
		expr, want := reference(line)
		cases = append(cases, fixture{line, expr, want})
		if got := constraint.IsGoBuild(line); got != want {
			log.Fatalf("line %q: Go %t, want %t", line, got, want)
		}
		fmt.Fprint(&wire, 0)
		for _, b := range []byte(line) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
		result := strconv.FormatBool(want)
		for _, b := range []byte(expr) {
			result += fmt.Sprintf(" %d", b)
		}
		expected = append(expected, result)
	}
	for _, prefix := range []string{"", marker, " " + marker, "//go:Build"} {
		for _, suffix := range []string{"", " linux", "linux ", "\t!", "\u00a0linux", "\u2028linux", "\u200blinux", "\xff", "\nlinux"} {
			for _, end := range []string{"", "\n", "\r\n", "\n\n"} {
				record(prefix + suffix + end)
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			suffix := make([]byte, random.Intn(32))
			random.Read(suffix)
			prefix := marker
			switch i % 4 {
			case 1:
				prefix += " "
			case 2:
				prefix += string(rune(random.Intn(utf8.MaxRune + 1)))
			case 3:
				prefix = marker[:random.Intn(len(marker))]
			}
			record(prefix + string(suffix))
		}
	}
	f, err := os.CreateTemp("", "golean-build-directives-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(cases)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_BUILD_DIRECTIVES", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanSplitGoBuild",
		"difftest/go/build/constraint/is-go-build/testdata/split_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-constraint-is-go-build", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean build directive cases matched per declaration\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
