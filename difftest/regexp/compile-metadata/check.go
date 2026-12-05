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
	var input bytes.Buffer
	cases := 0
	appendCase := func(fields ...int) {
		for i, n := range fields {
			if i != 0 {
				input.WriteByte(' ')
			}
			fmt.Fprint(&input, n)
		}
		input.WriteByte('\n')
		cases++
	}
	add := func(mode, longest int, pattern string) {
		row := []int{mode, longest}
		for _, b := range []byte(pattern) {
			row = append(row, int(b))
		}
		appendCase(row...)
	}
	for _, pattern := range []string{"", "a", "a|ab", "(ab)(c)", "^a$", "^a+$", "^a?b$", "^([ab]|[bc])$",
		"abc.*", "a{0}", "a{2,3}", "(?P<x>a)", "(?i:k)", "é☀", "�", "[", "a)", "(a", "a[", "\\", "\xff"} {
		for _, mode := range []int{0, 212} {
			for longest := range 2 {
				add(mode, longest, pattern)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			a, b := fmt.Sprintf("%c", rune('a'+random.IntN(10))), fmt.Sprintf("%c", rune('a'+random.IntN(10)))
			num := random.IntN(8)
			pattern := ""
			switch random.IntN(10) {
			case 0:
				pattern = strings.Repeat(a, num) + b
			case 1:
				pattern = "(" + a + b + ")(" + b + ")"
			case 2:
				pattern = "^" + a + "{" + fmt.Sprint(num) + "}" + b + "$"
			case 3:
				pattern = "^(" + a + "|" + b + ")$"
			case 4:
				pattern = a + "|" + a + b
			case 5:
				pattern = "[ab]" + a + "+"
			case 6:
				pattern = "(?P<x>" + a + ")" + b
			case 7:
				pattern = "(?i:" + a + ")" + b
			case 8:
				pattern = a + "["
			case 9:
				pattern = a + "é" + b
			}
			add(random.IntN(2)*212, random.IntN(2), pattern)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-compile-metadata-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_COMPILE_METADATA_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpCompileMetadata", "difftest/regexp/compile-metadata/testdata/probe_test.go"); err != nil {
		return err
	}
	goOutput, err := os.ReadFile(output)
	if err != nil {
		return err
	}
	expected := strings.Split(strings.TrimSuffix(string(goOutput), "\n"), "\n")
	if len(expected) != cases {
		return fmt.Errorf("Go returned %d rows, want %d", len(expected), cases)
	}
	fixtures := strings.Split(input.String(), "\n")
	for i, got := range check.LeanRows("godiff-regexp-compile-metadata", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp compilation fixtures matched for all six declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
