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
}

func run() error {
	var wire bytes.Buffer
	var cases []testCase
	record := func(mode, spaces, length int) {
		tag := strings.Repeat("a", length)
		inputs := []string{"(" + tag + ") ||", "(" + tag, "(", "()", tag + " &&", tag + "&", "", ")"}
		lookaheads := []string{"||", "", "", "", "&&", "", "", ""}
		cases = append(cases, testCase{Input: strings.Repeat(" ", spaces) + inputs[mode], Lookahead: lookaheads[mode]})
		fmt.Fprintln(&wire, mode, spaces, length)
	}
	for mode := range 8 {
		for _, spaces := range []int{0, 1, 16} {
			record(mode, spaces, 1)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			record(i%8, random.Intn(32), 1+random.Intn(64))
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-atom", len(cases), &wire) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-constraint-atom-*")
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
	if err := os.Setenv("GOLEAN_CONSTRAINT_ATOM_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/go/build/constraint/atom/testdata/atom_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanConstraintAtom", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean atom cases matched\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
