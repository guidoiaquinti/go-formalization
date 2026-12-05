package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input strings.Builder
	var fixtures []string
	patterns := []string{"", "a", "^a$", "^ab$", "^(a)(b*)$", "^a*$", "^.$", "a|ab", "(a|ab)(b?)", "(a*)*", "(?i:k)", `\b(a+)\b`, "(.*)b", "(é|�)+", "(?s:.)", "(a){0}", "(a)?(b*)", "^(a|(é))$", "((a)?)"}
	texts := []string{"", "a", "ab", "abb", "aaa", "a b", "a\nb", "éa", "é", "kK", "\xff"}
	appendCase := func(pattern, text string, longest, limit, receive int) {
		fmt.Fprintf(&input, "%q %q %d %d %d\n", pattern, text, longest, limit, receive)
		fixtures = append(fixtures, fmt.Sprintf("%q / %q longest=%d limit=%d receive=%d", pattern, text, longest, limit, receive))
	}
	for _, pattern := range patterns {
		for _, sample := range texts {
			for longest := range 2 {
				appendCase(pattern, sample, longest, longest-1, longest+1)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var sample strings.Builder
			for range random.IntN(16) {
				sample.WriteString([]string{"a", "b", "c", "d", " ", "\n", "é", "K", "\xff"}[random.IntN(9)])
			}
			appendCase(patterns[random.IntN(len(patterns))], sample.String(), random.IntN(2), random.IntN(9)-3, random.IntN(5)+1)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-all-iterators-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, "input"), []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_ALL_ITERATORS_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpAllIterators", "difftest/regexp/all-iterators/testdata/probe_test.go"); err != nil {
		return err
	}
	goOutput, err := os.ReadFile(filepath.Join(tmp, "output"))
	if err != nil {
		return err
	}
	modelInput, err := os.ReadFile(filepath.Join(tmp, "programs"))
	if err != nil {
		return err
	}
	expected := strings.Split(strings.TrimSuffix(string(goOutput), "\n"), "\n")
	if len(expected) != len(fixtures) {
		return fmt.Errorf("Go returned %d rows, want %d", len(expected), len(fixtures))
	}
	for i, got := range check.LeanRows("godiff-regexp-all-iterators", len(expected), bytes.NewReader(modelInput)) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp all iterator fixtures matched across eight declarations\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
