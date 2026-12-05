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
	appendCase := func(pattern, text string, longest, position, pc, caps int) {
		fmt.Fprintf(&input, "%q %q %d %d %d %d\n", pattern, text, longest, position, pc, caps)
		fixtures = append(fixtures, fmt.Sprintf("%q / %q longest=%d pos=%d pc=%d cap=%d", pattern, text, longest, position, pc, caps))
	}
	patterns := []string{"", "a", "a|ab", "(a|ab)(b?)", "^a$", "a*", "a?", "^([^a]|a)$",
		"(a*)*", "(?i:k)", `\b(a+)\b`, "(.*)b", `[^\x00-\x{10ffff}]`, "(é|�)+", "(?s:.)", "."}
	for _, pattern := range patterns {
		for _, text := range []string{"", "a", "ab", "abb", "aaa", "a b", "a\nb", "éa", "kK", "\xff"} {
			for longest := range 2 {
				appendCase(pattern, text, longest, 0, 1, 1)
				appendCase(pattern, text, longest, len(text), 2, 0)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			pattern := patterns[random.IntN(len(patterns))]
			if random.IntN(2) == 0 {
				x, y := byte('a'+random.IntN(4)), byte('a'+random.IntN(4))
				pattern = fmt.Sprintf("(%c|%c)%c?", x, y, x)
			}
			var text strings.Builder
			for range random.IntN(16) {
				text.WriteString([]string{"a", "b", "c", "d", " ", "\n", "é", "K", "\xff"}[random.IntN(9)])
			}
			appendCase(pattern, text.String(), random.IntN(2), random.IntN(text.Len()+1), random.IntN(10), random.IntN(2))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-machine-match-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, "input"), []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_MACHINE_MATCH_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpMachineMatch", "difftest/regexp/machine-match/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-machine-match", len(expected), bytes.NewReader(modelInput)) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp machine fixtures matched for all three declarations\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
