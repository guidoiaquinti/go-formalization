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
	Prefix, Tree, Want []int
}

func tree(random *rand.Rand, depth int, tokens []int) []int {
	if depth == 0 || random.Intn(3) == 0 {
		return append(tokens, random.Intn(10))
	}
	tokens = tree(random, depth-1, tokens)
	tokens = tree(random, depth-1, tokens)
	return append(tokens, -1)
}

func run() error {
	var wire bytes.Buffer
	var cases []testCase
	var expected []string
	record := func(prefix, tokens []int) {
		fmt.Fprint(&wire, len(prefix))
		for _, x := range prefix {
			fmt.Fprint(&wire, " ", x)
		}
		want := append([]int(nil), prefix...)
		for _, token := range tokens {
			fmt.Fprint(&wire, " ", token)
			if token >= 0 {
				want = append(want, token)
			}
		}
		fmt.Fprintln(&wire)
		cases = append(cases, testCase{prefix, tokens, want})
		rendered := strings.Trim(fmt.Sprint(want), "[]")
		expected = append(expected, rendered+" | "+rendered)
	}
	for _, prefix := range [][]int{nil, {0}, {3, 2, 1}} {
		for _, tokens := range [][]int{{0}, {1}, {2}, {3}, {1, 0, -1}, {1, 2, -1, 3, -1}, {1, 2, 3, -1, -1}} {
			record(prefix, tokens)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			prefix := make([]int, random.Intn(5))
			for i := range prefix {
				prefix[i] = random.Intn(10)
			}
			record(prefix, tree(random, 5, nil))
		}
	}

	file, err := os.CreateTemp("", "golean-append-split-and-*")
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
	if err := os.Setenv("GOLEAN_SPLIT_AND_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/go/build/constraint/append-split-and/testdata/split_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanAppendSplit", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-constraint-append-split-and", len(expected), &wire) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean split cases matched per operator\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
