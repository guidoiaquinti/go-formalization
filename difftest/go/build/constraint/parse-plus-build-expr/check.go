package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Input, Want string
}

func run() error {
	var wire bytes.Buffer
	var cases []testCase
	record := func(input string) {
		wire.WriteByte('0')
		for clause := range strings.FieldsSeq(input) {
			for literal := range strings.SplitSeq(clause, ",") {
				for _, b := range []byte(literal) {
					fmt.Fprint(&wire, " ", b)
				}
				tag, _ := strings.CutPrefix(literal, "!")
				valid := tag != "" && strings.IndexFunc(tag, func(r rune) bool {
					return r != '.' && r != '_' && !unicode.In(r, unicode.L, unicode.Nd)
				}) == -1
				if valid {
					wire.WriteString(" -1")
				} else {
					wire.WriteString(" -2")
				}
			}
			wire.WriteString(" -3")
		}
		wire.WriteByte('\n')
		cases = append(cases, testCase{Input: input})
	}
	for _, input := range []string{"", "\t\u00a0", ",", "!", "!!a", "!a-b", "a,b,c x,y z", "日本語٣,._", "\xff,!,!\xff", "a\u2003b"} {
		record(input)
	}
	for _, separator := range []string{",", " ", ",a "} {
		for _, count := range []int{50, 51, 100, 101, 102} {
			record(strings.Repeat("a"+separator, count-1) + "b")
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			var input strings.Builder
			literals := []string{"", "a", "go1.27", "日本٣", "!", "!x", "!!x", "x-y", "\xff", "._", "!?"}
			separators := []string{",", " ", "\t", "\u00a0"}
			for i := range random.Intn(15) {
				if i != 0 {
					input.WriteString(separators[random.Intn(len(separators))])
				}
				input.WriteString(literals[random.Intn(len(literals))])
			}
			record(input.String())
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-parse-plus-build-expr", len(cases), &wire) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-legacy-constraint-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := gob.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_LEGACY_CONSTRAINT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/go/build/constraint/parse-plus-build-expr/testdata/legacy_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanLegacyConstraint", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean legacy expression cases matched\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
