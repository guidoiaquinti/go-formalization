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
	onePatterns := []string{"^a$", "^ab$", "^(a)(b*)$", "^a*$", "^a+b$", "^([ab])$", "^.$", "^é$"}
	patterns := []string{"", "a", "a|ab", "(a|ab)(b?)", "a*", "a?", "(a*)*", "(?i:k)", `\b(a+)\b`, "(.*)b", "(é|�)+", "(?s:.)"}
	texts := []string{"", "a", "ab", "abb", "aaa", "a b", "a\nb", "éa", "é", "kK", "\xff"}
	appendCase := func(one, oneText, pattern, text string, longest, position, caps, mode, bytes int) {
		fmt.Fprintf(&input, "%q %q %q %q %d %d %d %d %d\n", one, oneText, pattern, text, longest, position, caps, mode, bytes)
		fixtures = append(fixtures, fmt.Sprintf("%q / %q and %q / %q", one, oneText, pattern, text))
	}
	for i, one := range onePatterns {
		for _, sample := range texts {
			for mode := range 3 {
				for bytes := range 2 {
					appendCase(one, sample, patterns[i], sample, bytes, 0, mode%2, mode, bytes)
				}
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
			oneText := texts[random.IntN(len(texts))]
			appendCase(onePatterns[random.IntN(len(onePatterns))], oneText, patterns[random.IntN(len(patterns))], sample.String(),
				random.IntN(2), random.IntN(len(oneText)+1), random.IntN(2), random.IntN(3), random.IntN(2))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-execute-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, "input"), []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_EXECUTE_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpExecute", "difftest/regexp/execute/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-execute", len(expected), bytes.NewReader(modelInput)) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp execution fixtures matched for both declarations\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
