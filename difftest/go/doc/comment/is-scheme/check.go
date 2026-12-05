package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func compare() error {
	names := []string{"file", "ftp", "gopher", "http", "https", "mailto", "nntp"}
	var input strings.Builder
	var expected []string
	add := func(raw string) {
		_, want := slices.BinarySearch(names, raw)
		expected = append(expected, strconv.FormatBool(want))
		if want {
			input.WriteByte('1')
		} else {
			input.WriteByte('0')
		}
		for i := range len(raw) {
			fmt.Fprintf(&input, " %d", raw[i])
		}
		input.WriteByte('\n')
	}

	add("")
	for first := range 256 {
		add(string([]byte{byte(first)}))
		for second := range 256 {
			add(string([]byte{byte(first), byte(second)}))
		}
	}
	for _, name := range names {
		for capitalization := range 1 << len(name) {
			raw := []byte(name)
			for i := range raw {
				if capitalization&(1<<i) != 0 {
					raw[i] -= 'a' - 'A'
				}
			}
			add(string(raw))
		}
		add(" " + name)
		add(name + ":")
		add(name + "\x00")
		add(name + "\xff")
	}
	seeds := []uint64{17, 103, 2027}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			name := names[random.IntN(len(names))]
			switch i % 4 {
			case 0:
				add(name)
			case 1:
				raw := []byte(name)
				raw[random.IntN(len(raw))] = byte(random.Uint32())
				add(string(raw))
			case 2:
				add(name[:random.IntN(len(name))])
			case 3:
				raw := make([]byte, random.IntN(32))
				for j := range raw {
					raw[j] = byte(random.Uint32())
				}
				add(string(raw))
			}
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-comment-is-scheme-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, []byte(input.String()), 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_COMMENT_IS_SCHEME_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/comment/is-scheme/testdata/is_scheme_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanIsScheme", fixture); err != nil {
		return err
	}
	const executable = "godiff-doc-comment-is-scheme"
	for i, got := range check.LeanRows(executable, len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %s", i, got, expected[i])
		}
	}
	fmt.Printf("go/doc/comment.isScheme: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(expected), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
