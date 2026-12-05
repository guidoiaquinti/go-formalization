package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input strings.Builder
	var fixtures []string
	appendCase := func(pattern string) {
		fmt.Fprintln(&input, strconv.Quote(pattern))
		fixtures = append(fixtures, pattern)
	}
	for _, pattern := range []string{"", "a", "^a$", "^a$|^b$", "^a*", "^a*$", "^a?b$", "^a?ab$",
		"^a{995}$", "^a{996}$", "^a{997}$", "^a{1000}$", "<no-start>", `[^\x00-\x{10FFFF}]`, `\A(?i:K|a)\z`,
		"^((ab|cd)+)$", "^(a|)$", "^((a|)*)$", "^([ab]|[bc])$", "^((?i:a)|A)$", "^.*?b$", "^(.*b|.*c)$"} {
		appendCase(pattern)
	}
	atoms := []string{"a", "b", "é", "K", "�", ".", "(?s:.)", "[ab]", "[^ab]", "(?i:k)", `\b`, "()", "(?:a|bc)"}
	quantifier := []string{"", "*", "+", "?", "{0,2}", "{2,3}"}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			part := func() string {
				return "(?:" + atoms[random.IntN(len(atoms))] + ")" + quantifier[random.IntN(len(quantifier))]
			}
			body := part()
			switch random.IntN(4) {
			case 1:
				body = "(?:" + body + "|" + part() + ")"
			case 2:
				body += part()
			case 3:
				body = "(" + body + "|" + part() + ")" + part()
			}
			start, end := "^", "$"
			if random.IntN(10) == 0 {
				start = ""
			}
			if random.IntN(5) == 0 {
				end = ""
			}
			appendCase(start + body + end)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-compile-onepass-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, "input"), []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_COMPILE_ONEPASS_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpCompileOnePass", "difftest/regexp/compile-onepass/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-regexp-compile-onepass", len(expected), bytes.NewReader(modelInput)) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%q): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic one-pass compiler fixtures matched both declarations\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
