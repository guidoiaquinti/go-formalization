package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const casesEnv = "GOLEAN_DOC_COMMENT_LEXICAL_BYTES_CASES"

func compare() error {
	var input bytes.Buffer
	var expected []string
	addPrefix := func(left, right []byte) {
		fmt.Fprintf(&input, "0 %d", len(left))
		for _, raw := range [][]byte{left, right} {
			for _, c := range raw {
				fmt.Fprintf(&input, " %d", c)
			}
		}
		input.WriteByte('\n')
		length := sort.Search(min(len(left), len(right)), func(i int) bool {
			return !bytes.HasPrefix(right, left[:i+1])
		})
		var output bytes.Buffer
		output.WriteByte('0')
		for _, c := range left[:length] {
			fmt.Fprintf(&output, ",%d", c)
		}
		expected = append(expected, output.String())
	}
	for c := range 256 {
		fmt.Fprintf(&input, "1 %d\n", c)
		ident := c == '_' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
		expected = append(expected, strconv.FormatBool(ident))
	}
	boundaries := [][2]string{
		{"", ""}, {"", "x"}, {"x", ""}, {"x", "y"},
		{"a", "ab"}, {"ab", "a"}, {"same", "same"},
		{"\xc3\xa9", "\xc3\xaa"}, {"\x00\xff\x01", "\x00\xff\x02"},
	}
	for _, pair := range boundaries {
		addPrefix([]byte(pair[0]), []byte(pair[1]))
	}
	seeds := []uint64{17, 103, 2027}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		raw := func(length int) []byte {
			result := make([]byte, length)
			for i := range result {
				result[i] = byte(random.Uint32())
			}
			return result
		}
		for range 20000 {
			prefix := raw(random.IntN(41))
			left := raw(random.IntN(41))
			right := raw(random.IntN(41))
			addPrefix(append(bytes.Clone(prefix), left...), append(bytes.Clone(prefix), right...))
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-comment-lexical-bytes-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/comment/lexical-bytes/testdata/lexical_bytes_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanLexicalBytes", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-lexical-bytes", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("go/doc/comment lexical bytes: %s (%s/%s) and Lean agree on 256 identifier bytes and %d prefix pairs (PCG seeds %v, stream 0)\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, len(expected)-256, seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
