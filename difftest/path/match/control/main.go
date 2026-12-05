package main

import (
	"fmt"
	"log"
	"path"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func checkMatch() {
	cases := []struct {
		pattern, name string
		matched       bool
		err           error
	}{
		{"", "", true, nil},
		{"", "x", false, nil},
		{"a", "ab", false, nil},
		{"*a", "baaa", true, nil},
		{"*a", "dir/a", false, nil},
		{"dir/*", "dir/a", true, nil},
		{"dir/*", "dir/a/b", false, nil},
		{"a\\*b", "a*b", true, nil},
		{"[^a-c]?", "dé", true, nil},
		{"[^a-c]?", "d/", false, nil},
		{"z*[", "x", false, path.ErrBadPattern},
		{"z*[ok]", "x", false, nil},
	}
	for _, test := range cases {
		if matched, err := path.Match(test.pattern, test.name); matched != test.matched || err != test.err {
			log.Fatalf("Match(%q,%q)=(%t,%v), want (%t,%v)",
				test.pattern, test.name, matched, err, test.matched, test.err)
		}
	}

	// A tempting early mismatch return bypasses validation in a later chunk.
	matched, err := path.Match("z", "x")
	if matched || err != nil {
		log.Fatalf("early mismatch mutant returned (%t,%v), want its discarded syntax error", matched, err)
	}
	// Trying a later suffix without checking slash boundaries yields a match.
	_, suffix, _ := strings.Cut("dir/a", "/")
	if matched, err := path.Match("a", suffix); !matched || err != nil {
		log.Fatalf("cross-slash retry mutant returned (%t,%v), want true and no error", matched, err)
	}
	fmt.Printf("%d Match cases passed; early mismatch and cross-slash retry mutants disagreed\n", len(cases))
}

func main() {
	checkMatch()
	const fixture = "difftest/path/match/control/testdata/match_chunk_test.go"
	const exports = "difftest/path/chunks/testdata/export_chunks_test.go"
	if err := check.TestInPackage("path", "TestGoLeanPathMatchChunkControl", fixture, exports); err != nil {
		log.Fatal(err)
	}
}
