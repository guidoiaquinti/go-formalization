package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const stable = " 2 0 0 1 1 1 1 0"
const first = " 0 2 0 3 1 2 2 0"
const repeat = " 0 2 2 2 3 3 1 1"
const distinct = " 1 1 2 2 3 3 1 1"
const nilPath = " 0 2 0 0 1 -1 0 0"
const emptyPath = " 1 1 0 0 2 0 0 0"

var witnesses = []struct{ name, wire, want string }{
	{"independent keys and distinct nodes", "1 1" + stable + first + distinct,
		"1,_,_:_,_,0/1/1/1/1/false;1,_,1:0/3/1/2/2/false,_,0/1/1/1/1/false;1,3,1:0/3/1/2/2/false,2/2/3/3/1/true,0/1/1/1/1/false"},
	{"replace one selection on the same node", "1 1" + stable + first + repeat,
		"1,_,_:_,_,0/1/1/1/1/false;1,_,1:0/3/1/2/2/false,_,0/1/1/1/1/false;1,_,3:2/2/3/3/1/true,_,0/1/1/1/1/false"},
	{"uses enabled alone", "1 0" + stable + first + repeat, "1,_,_:-;1,_,1:-;1,_,3:-"},
	{"selections enabled alone", "0 1" + stable + first + distinct,
		"-:_,_,0/1/1/1/1/false;-:0/3/1/2/2/false,_,0/1/1/1/1/false;-:0/3/1/2/2/false,2/2/3/3/1/true,0/1/1/1/1/false"},
	{"both maps absent", "0 0" + stable + first + distinct, "-:-;-:-;-:-"},
	{"nil and nonnil empty path references", "1 1" + stable + nilPath + emptyPath,
		"1,_,_:_,_,0/1/1/1/1/false;1,_,1:0/0/1/-1/0/false,_,0/1/1/1/1/false;1,2,1:0/0/1/-1/0/false,0/0/2/0/0/false,0/1/1/1/1/false"},
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-checker-record-selection-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "go-rows")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_RECORD_SELECTION", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TYPES_CHECKER_RECORD_SELECTION")
	const fixture = "difftest/go/types/checker-record-selection/testdata/checker_record_selection_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerRecordSelection", fixture); err != nil {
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
					return fmt.Errorf("%s: Go %q, want %q", x.name, result, x.want)
				}
				seen[row] = true
			}
		}
	}
	var input strings.Builder
	for _, x := range witnesses {
		if !seen[x.wire] {
			return fmt.Errorf("missing Go witness %s (%s)", x.name, x.wire)
		}
		fmt.Fprintln(&input, x.wire)
	}
	for i, got := range check.LeanRows("godiff-go-types-checker-record-selection", len(witnesses), strings.NewReader(input.String())) {
		if x := witnesses[i]; got != x.want {
			return fmt.Errorf("%s: Lean %q, want %q", x.name, got, x.want)
		}
	}
	fmt.Printf("Go and Lean passed %d independent selection recording witnesses.\n", len(witnesses))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
