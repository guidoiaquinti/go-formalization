package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Input, Output []int
	Negate        bool
	BuildLines    string
}

func tree(random *rand.Rand, depth int, tokens []int) []int {
	if depth == 0 {
		return append(tokens, random.Intn(4))
	}
	switch random.Intn(4) {
	case 0:
		return append(tokens, random.Intn(4))
	case 1:
		return append(tree(random, depth-1, tokens), -1)
	case 2:
		return append(tree(random, depth-1, tree(random, depth-1, tokens)), -2)
	default:
		return append(tree(random, depth-1, tree(random, depth-1, tokens)), -3)
	}
}

func run() error {
	var wire bytes.Buffer
	var cases []testCase
	record := func(tokens []int, negate bool) {
		if negate {
			wire.WriteByte('1')
		} else {
			wire.WriteByte('0')
		}
		for _, token := range tokens {
			fmt.Fprint(&wire, " ", token)
		}
		fmt.Fprintln(&wire)
		cases = append(cases, testCase{Input: tokens, Negate: negate})
	}
	for _, tokens := range [][]int{{0}, {0, -1}, {0, -1, -1}, {0, 1, -2}, {0, 1, -3}, {0, 1, -2, 2, -1, -3, -1}, {0, 1, 2, 3, -3, -2, -3}} {
		record(tokens, false)
		record(tokens, true)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			record(tree(random, 5, nil), i%2 == 0)
		}
	}
	for i, line := range check.LeanRows("godiff-constraint-push-not", len(cases), &wire) {
		normalized, buildLines, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("row %d: missing legacy lines", i)
		}
		cases[i].BuildLines = buildLines
		for _, field := range strings.Fields(normalized) {
			token, err := strconv.Atoi(field)
			if err != nil {
				return err
			}
			cases[i].Output = append(cases[i].Output, token)
		}
	}
	file, err := os.CreateTemp("", "golean-push-not-*")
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
	if err := os.Setenv("GOLEAN_PUSH_NOT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/go/build/constraint/push-not/testdata/push_not_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanPushNot", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean cases matched per declaration\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
