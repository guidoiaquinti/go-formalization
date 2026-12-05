package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

// classify selects the requested witness shapes out of parsed native fixtures.
// Each expected truth value is fixed for the boundary being exercised.
func classify(wire string) (name, want string, err error) {
	words := strings.Fields(wire)
	if len(words) < 3 {
		return "", "", fmt.Errorf("bad nil witness row")
	}
	switch {
	case words[0] == "-1" && words[1] == "5" && words[2] == "-1":
		return "parenthesized non-identifier", "false", nil
	case words[0] == "1" && words[1] == "5" && words[2] == "-1":
		return "parenthesized ordinary identifier", "false", nil
	case words[0] != "0":
		return "", "", nil
	}
	position, err := strconv.Atoi(words[2])
	if err != nil {
		return "", "", err
	}
	var ordinaryStarts []int
	for i := 3; i < len(words); {
		if words[i] == "-1" {
			i++
			continue
		}
		if i+2 >= len(words) {
			return "", "", fmt.Errorf("bad lexical binding at %d", i)
		}
		if words[i] == "0" && words[i+2] == "0" {
			start, err := strconv.Atoi(words[i+1])
			if err != nil {
				return "", "", err
			}
			ordinaryStarts = append(ordinaryStarts, start)
		}
		i += 3
	}
	if len(ordinaryStarts) == 0 && position == -1 {
		switch words[1] {
		case "0":
			return "unshadowed nil", "true", nil
		case "5":
			return "five layers around unshadowed nil", "true", nil
		}
	}
	if words[1] != "5" {
		return "", "", nil
	}
	if len(ordinaryStarts) == 1 {
		switch position {
		case -1:
			return "shadow with NoPos", "false", nil
		case ordinaryStarts[0] - 1:
			return "before local shadow", "true", nil
		case ordinaryStarts[0]:
			return "at local shadow", "false", nil
		}
	}
	if len(ordinaryStarts) == 2 && position == ordinaryStarts[0]-1 {
		return "outer shadow visible before nested shadow", "false", nil
	}
	return "", "", nil
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-checker-nil-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "go-rows")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_NIL", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TYPES_CHECKER_NIL")
	const fixture = "difftest/go/types/checker-nil/testdata/checker_nil_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerNil", fixture); err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var input strings.Builder
	var names, wants []string
	seen := make(map[string]bool)
	for line := range strings.SplitSeq(strings.TrimSpace(string(raw)), "\n") {
		wire, result, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("malformed fixture row")
		}
		name, want, err := classify(wire)
		if err != nil {
			return err
		}
		if name == "" {
			continue
		}
		if result != want {
			return fmt.Errorf("%s: Go %q, want %q", name, result, want)
		}
		if !seen[name] {
			seen[name] = true
			fmt.Fprintln(&input, wire)
			names = append(names, name)
			wants = append(wants, want)
		}
	}
	const cases = 8
	if len(names) != cases {
		return fmt.Errorf("found %d boundary witness kinds, want %d", len(names), cases)
	}
	for i, got := range check.LeanRows("godiff-go-types-checker-nil", cases, strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("%s: Lean %q, want %q", names[i], got, wants[i])
		}
	}
	fmt.Printf("Go and Lean passed %d independent nil-recognition witnesses.\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
