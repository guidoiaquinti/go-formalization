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
	valid := 0
	patterns := []string{"", "a", "^a$", "^ab$", "^(a)(b*)$", "^a*$", "^.$", "a|ab", "(a|ab)(b?)", "(a*)*", "(?i:k)", `\b(a+)\b`, "(.*)b", "(é|�)+", "(?s:.)", "(", "[", "*", "a**"}
	texts := []string{"", "a", "ab", "abb", "aaa", "a b", "a\nb", "éa", "é", "kK", "\xff"}
	appendCase := func(pattern, text string, longest int) {
		fmt.Fprintf(&input, "%q %q %d\n", pattern, text, longest)
		switch pattern {
		case "(", "[", "*", "a**":
		default:
			valid++
		}
		fixtures = append(fixtures, fmt.Sprintf("%q / %q longest=%d", pattern, text, longest))
	}
	for _, pattern := range patterns {
		for _, sample := range texts {
			for longest := range 2 {
				appendCase(pattern, sample, longest)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 24000 {
			var sample strings.Builder
			for range random.IntN(16) {
				sample.WriteString([]string{"a", "b", "c", "d", " ", "\n", "é", "K", "\xff"}[random.IntN(9)])
			}
			appendCase(patterns[random.IntN(len(patterns))], sample.String(), random.IntN(2))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-match-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, "input"), []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_MATCH_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpMatchWrappers", "difftest/regexp/match/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-match", len(expected), bytes.NewReader(modelInput)) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp match fixtures matched across six declarations (%d valid)\n", len(expected), valid)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
