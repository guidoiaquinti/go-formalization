package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func render(data []byte) string {
	var result bytes.Buffer
	result.WriteByte('0')
	for _, b := range data {
		fmt.Fprintf(&result, ",%d", b)
	}
	return result.String()
}

func compare() error {
	var input bytes.Buffer
	var expected []string
	add := func(data []byte, present bool) {
		if present {
			input.WriteByte('1')
		} else {
			input.WriteByte('0')
		}
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		leading := len(data) - len(bytes.TrimLeft(data, " \t"))
		result := "panic"
		if present {
			result = render(append(bytes.Clone(bytes.TrimRight(data, " \t")), '\n'))
		}
		penalty := "panic"
		if len(data) > 0 {
			penalty = "64"
			if bytes.LastIndexAny(data, ".,:;") == len(data)-1 {
				penalty = "0"
			}
		}
		expected = append(expected, fmt.Sprintf("%t|%s|%s|%s", leading > 0, render(data[:leading]), result, penalty))
	}
	for _, data := range []string{"", " ", "\t \t", "\r\n", " x \t", "\t\xff.", "\u00a0", " .\t"} {
		add([]byte(data), true)
		add([]byte(data), false)
	}
	for b := range 256 {
		add([]byte{byte(b)}, true)
	}
	seeds := []uint64{17, 103, 2027}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			head, tail := random.IntN(9), random.IntN(9)
			data := make([]byte, head+random.IntN(49)+tail)
			for i := range data {
				switch {
				case i < head || i >= len(data)-tail:
					data[i] = " \t"[random.IntN(2)]
				default:
					data[i] = byte(random.Uint32())
				}
			}
			add(data, random.IntN(2) == 0)
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-comment-layout-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, input.Bytes(), 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_COMMENT_LAYOUT_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/comment/line-layout/testdata/line_layout_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanLineLayout", fixture); err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-line-layout", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("go/doc/comment line layout: %s (%s/%s), %d profiles (PCG seeds %v, stream 0)\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, len(expected), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
