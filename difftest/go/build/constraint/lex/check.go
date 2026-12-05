package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"unicode"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Input  string
	Offset int
	Want   string
}

func run() error {
	var wire bytes.Buffer
	var cases []testCase
	record := func(input string, start int) {
		fmt.Fprint(&wire, start)
		for suffix := input[start:]; suffix != ""; {
			r, size := utf8.DecodeRuneInString(suffix)
			packed := int(r)*8 + (size-1)*2
			if unicode.In(r, unicode.L, unicode.Nd) {
				packed++
			}
			fmt.Fprint(&wire, " ", packed)
			suffix = suffix[size:]
		}
		fmt.Fprintln(&wire)
		cases = append(cases, testCase{Input: input, Offset: start})
	}

	for _, suffix := range []string{"", " ", "\t", "(", ")", "!", "&", "|", "||", "&&", "&|", "|&", "abc_.٣!", "日本語 ", "𐐀\x00", "\xff", "\n", " ", "́", ".\xff"} {
		record(suffix, 0)
		record("prefix \t"+suffix, len("prefix"))
	}
	for value := range 256 {
		record(string([]byte{byte(value)}), 0)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			suffix := make([]byte, random.Intn(32))
			random.Read(suffix)
			switch i % 3 {
			case 1:
				suffix = append([]byte(" \t日本語٣_."), suffix...)
			case 2:
				const tokens = "()!&|"
				suffix = append([]byte{tokens[random.Intn(len(tokens))]}, suffix...)
			}
			record(string(suffix), random.Intn(len(suffix)+1))
		}
	}

	for i, got := range check.LeanRows("godiff-constraint-lex", len(cases), &wire) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-constraint-lex-*")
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
	if err := os.Setenv("GOLEAN_CONSTRAINT_LEX_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/go/build/constraint/lex/testdata/lex_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanConstraintLex", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean lexer cases matched\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
