package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const casesEnv = "GOLEAN_DOC_COMMENT_IS_BLANK_CASES"

func compare() error {
	var input strings.Builder
	var expected []bool
	add := func(raw []byte) {
		input.WriteByte('0')
		for _, b := range raw {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		text := string(raw)
		expected = append(expected, text == "" || text == "\n")
	}
	add(nil)
	for first := range 256 {
		add([]byte{byte(first)})
		for second := range 256 {
			add([]byte{byte(first), byte(second)})
		}
	}
	seeds := []uint64{17, 103, 2027}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			raw := make([]byte, 3+random.IntN(126))
			for i := range raw {
				raw[i] = byte(random.Uint32())
			}
			add(raw)
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-comment-is-blank-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/comment/is-blank/testdata/is_blank_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanIsBlank", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-is-blank", len(expected), strings.NewReader(input.String())) {
		if got != strconv.FormatBool(expected[i]) {
			return fmt.Errorf("case %d: Lean returned %q, want %t", i, got, expected[i])
		}
	}
	fmt.Printf("go/doc/comment.isBlank: %s (%s/%s) and Lean agree on %d byte strings (PCG seeds %v, stream 0)\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, len(expected), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
