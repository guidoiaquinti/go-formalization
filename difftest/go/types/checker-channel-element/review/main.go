package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var witnesses = []struct{ wire, want string }{
	{"0 2 0 1 1 1", "elem:1"},
	{"1 5 0 4 2 4", "elem:4"},
	{"1 2 1 1", "receive:send-only@2"},
	{"0 5 2 1", "send:receive-only@5"},
	{"0 2 0 1 0 4", "send:element@2"},
	{"1 5 0 1 0 2 1 1", "receive:element@5"},
	{"1 5 0 1 1 1 0 2", "receive:send-only@5"},
	{"0 2 3 0", "send:non-channel@2"},
	{"1 5", "receive:no-specific@5"},
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-channel-element-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "go-rows")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_CHANNEL_ELEMENT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TYPES_CHECKER_CHANNEL_ELEMENT")
	const fixture = "difftest/go/types/checker-channel-element/testdata/checker_channel_element_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerChannelElement", fixture); err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	seen := make(map[string]bool)
	for line := range strings.SplitSeq(strings.TrimSpace(string(raw)), "\n") {
		row, result, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("malformed fixture row")
		}
		for _, x := range witnesses {
			if row == x.wire {
				if result != x.want {
					return fmt.Errorf("%s: Go %q, want %q", row, result, x.want)
				}
				seen[row] = true
			}
		}
	}
	var input strings.Builder
	for _, x := range witnesses {
		if !seen[x.wire] {
			return fmt.Errorf("missing Go witness %s", x.wire)
		}
		fmt.Fprintln(&input, x.wire)
	}
	for i, got := range check.LeanRows("godiff-go-types-checker-channel-element", len(witnesses), strings.NewReader(input.String())) {
		if x := witnesses[i]; got != x.want {
			return fmt.Errorf("%s: Lean %q, want %q", x.wire, got, x.want)
		}
	}
	fmt.Printf("Go and Lean passed %d independent channel-element witnesses.\n", len(witnesses))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
