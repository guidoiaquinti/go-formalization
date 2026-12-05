package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var tags = []string{
	"go1", "go1.27", "linux", "go1.0", "go1.-2", "prefixgo1.+9", "go1.007",
	"go1.999999999999999999999999", "go1.", "go1.2.3",
	"go1." + strconv.Itoa(math.MinInt), "go1." + strconv.Itoa(math.MaxInt),
}

type testCase struct {
	Tree          []int
	Sign          int
	Want          int
	WantGoVersion string
}

func tagVersion(tag string) int {
	if tag == "go1" {
		return 0
	}
	_, digits, ok := strings.Cut(tag, "go1.")
	if !ok {
		return -1
	}
	version, err := strconv.ParseInt(digits, 10, strconv.IntSize)
	if err != nil {
		return -1
	}
	return int(version)
}

func tree(random *rand.Rand, depth int, tokens []int) []int {
	if depth == 0 || random.Intn(4) == 0 {
		tag := random.Intn(len(tags) + 1)
		if tag == len(tags) {
			return append(tokens, -4)
		}
		return append(tokens, tag)
	}
	switch random.Intn(3) {
	case 0:
		return append(tree(random, depth-1, tokens), -1)
	case 1:
		return append(tree(random, depth-1, tree(random, depth-1, tokens)), -2)
	default:
		return append(tree(random, depth-1, tree(random, depth-1, tokens)), -3)
	}
}

func run() error {
	var table strings.Builder
	for _, tag := range tags {
		fmt.Fprint(&table, " ", tagVersion(tag))
	}
	var wire bytes.Buffer
	var cases []testCase
	record := func(tokens []int, sign int) {
		fmt.Fprint(&wire, math.MinInt, " ", sign, " ", len(tags), table.String())
		for _, token := range tokens {
			fmt.Fprint(&wire, " ", token)
		}
		fmt.Fprintln(&wire)
		cases = append(cases, testCase{Tree: tokens, Sign: sign})
	}
	signs := []int{math.MinInt, math.MinInt + 1, -1, 0, 1, math.MaxInt}
	for _, sign := range signs {
		for token := range len(tags) {
			record([]int{token}, sign)
			record([]int{token, -1}, sign)
		}
		for _, tokens := range [][]int{{-4}, {1, 2, -2}, {1, 2, -3}, {1, 2, -3, -1}, {1, -1, -1}} {
			record(tokens, sign)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			record(tree(random, 5, nil), signs[i%len(signs)])
		}
	}
	for i, got := range check.LeanRows("godiff-constraint-min-version", len(cases), &wire) {
		bound, version, ok := strings.Cut(got, "|")
		if !ok {
			return fmt.Errorf("row %d: missing version in %q", i, got)
		}
		want, err := strconv.Atoi(bound)
		if err != nil {
			return err
		}
		cases[i].Want = want
		cases[i].WantGoVersion = version
	}
	file, err := os.CreateTemp("", "golean-min-version-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	encodeErr := encoder.Encode(struct {
		Tags  []string
		Cases []testCase
	}{tags, cases})
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_MIN_VERSION_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/go/build/constraint/min-version/testdata/version_test.go"
	if err := check.TestInPackage("go/build/constraint", "TestGoLeanMinVersion", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean cases matched per version declaration\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
