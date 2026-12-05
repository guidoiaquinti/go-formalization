package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Input, Want, Lookahead string
	Size                   int
}

func run() error {
	var wire bytes.Buffer
	var cases []testCase
	record := func(mode, size, spaces, length int) {
		tag := strings.Repeat("a", length)
		inputs := []string{tag + " &&", "!" + tag + " ||", "!!" + tag, "&", "!&", "!", ")"}
		lookaheads := []string{"&&", "||", "", "", "", "", ""}
		cases = append(cases, testCase{Input: strings.Repeat(" ", spaces) + inputs[mode],
			Lookahead: lookaheads[mode], Size: size})
		fmt.Fprintln(&wire, mode, size, spaces, length)
	}
	sizes := []int{0, 998, 999, 1000, 1001}
	for mode := range 7 {
		for _, size := range sizes {
			record(mode, size, 1, 1)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			record(i%7, sizes[random.Intn(len(sizes))], random.Intn(32), 1+random.Intn(64))
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-parse-not", len(cases), &wire) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-constraint-parse-not-*")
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
	if err := os.Setenv("GOLEAN_CONSTRAINT_PARSE_NOT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/go/build/constraint/not-parser/testdata/not_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanParseNot", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean negation parser cases matched\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
