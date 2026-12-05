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
	patterns := []string{"", "a", "^a$", "^ab$", "^(a)(b*)$", "^a*$", "^.$", "a|ab", "(a|ab)(b?)", "(?i:k)", `\b(a+)\b`, "(.*)b", "(é|�)+", "(?s:.)", "(a){0}", "(a)?(b*)", "^(a|(é))$", "((a)?)", "a*?", "(?s:.*)"}
	texts := []string{"", "a", "ab", "abb", "aaa", "a b", "a\nb", "éa", "é", "kK", "\xff"}
	appendCase := func(pattern, text string, longest, pos, caps, dest, bytes int) {
		fmt.Fprintf(&input, "%q %q %d %d %d %d %d\n", pattern, text, longest, pos, caps, dest, bytes)
		fixtures = append(fixtures, fmt.Sprintf("%q / %q longest=%d pos=%d caps=%d dst=%d bytes=%d", pattern, text, longest, pos, caps, dest, bytes))
	}
	for _, pattern := range patterns {
		for _, sample := range texts {
			for longest := range 2 {
				appendCase(pattern, sample, longest, 0, 0, 0, longest)
				appendCase(pattern, sample, longest, 0, 1, 2, 1-longest)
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
			appendCase(patterns[random.IntN(len(patterns))], sample.String(), random.IntN(2), random.IntN(sample.Len()+1),
				random.IntN(3), random.IntN(3), random.IntN(2))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-backtrack-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, "input"), []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_BACKTRACK_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpBacktrack", "difftest/regexp/backtrack/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-backtrack", len(expected), bytes.NewReader(modelInput)) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp backtracking fixtures matched across two declarations\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
