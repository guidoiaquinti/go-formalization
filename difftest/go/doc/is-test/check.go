package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func compare() error {
	var native, lean strings.Builder
	var expected []string
	add := func(name, prefix string) {
		tail, matched := strings.CutPrefix(name, prefix)
		first, _ := utf8.DecodeRuneInString(tail)
		want := matched && !unicode.Is(unicode.Lower, first)
		result := strconv.FormatBool(want)
		expected = append(expected, result)
		fmt.Fprintf(&native, "x%x x%x %s\n", name, prefix, result)
		fmt.Fprint(&lean, len(prefix))
		for _, raw := range []string{prefix, name} {
			for i := range len(raw) {
				fmt.Fprintf(&lean, " %d", raw[i])
			}
		}
		lean.WriteByte('\n')
	}

	add("Test", "Test")
	for first := range 256 {
		add("Test"+string([]byte{byte(first)}), "Test")
		for second := range 256 {
			add("Test"+string([]byte{byte(first), byte(second)}), "Test")
		}
	}
	for _, pair := range [][2]string{
		{"", ""}, {"", "Test"}, {"Tests", "Test"}, {"Test名", "Test"},
		{"Test𐐨", "Test"}, {"Test𐐀", "Test"}, {"Testǅ", "Test"},
		{"\xc3\xa9", "\xc3"}, {"*Example", "Example"}, {"\xffT", "\xff"},
	} {
		add(pair[0], pair[1])
	}
	seeds := []uint64{17, 103, 2027}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			raw := make([]byte, random.IntN(21))
			for j := range raw {
				raw[j] = byte(random.Uint32())
			}
			suffix := string(raw)
			if i%2 == 0 {
				suffix = string(rune(random.IntN(unicode.MaxRune+1))) + suffix
			}
			prefix := []string{"", "Test", "Benchmark", "Example", "\xff"}[random.IntN(5)]
			name := prefix + suffix
			if i%5 == 0 {
				name = "!" + name
			}
			add(name, prefix)
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-is-test-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, []byte(native.String()), 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_IS_TEST_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/is-test/testdata/is_test_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanDocIsTest", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-is-test", len(expected), strings.NewReader(lean.String())) {
		if got != expected[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("go/doc.isTest: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(expected), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
