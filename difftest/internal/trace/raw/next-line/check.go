package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Input     []byte
	Failed    bool
	Want      []byte
	Remaining int
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	var expected []string
	add := func(lines []string, failed bool) {
		tc := testCase{Failed: failed}
		result := "eof"
		if failed {
			result = "error"
		}
		for i, line := range lines {
			trimmed := strings.TrimLeftFunc(line, unicode.IsSpace)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			tc.Want = []byte(line)
			tc.Remaining = len(lines) - i - 1
			fields := make([]string, len(line))
			for j := range len(line) {
				fields[j] = strconv.Itoa(int(line[j]))
			}
			result = strings.Join(fields, ",")
			break
		}
		if len(lines) != 0 {
			tc.Input = []byte(strings.Join(lines, "\r\n") + "\r\n")
		}
		flag := 0
		if failed {
			flag = 1
		}
		fmt.Fprint(&input, flag)
		for _, line := range lines {
			for i := range len(line) {
				fmt.Fprintf(&input, " %d", line[i])
			}
			fmt.Fprint(&input, " -1")
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
		expected = append(expected, fmt.Sprintf("%s|%d", result, tc.Remaining))
	}
	samples := []string{"", "\t", "#", "\u2007# comment", "\u3000", "Trace Go1.26", "  payload# tail", "\xff", "🐈"}
	for _, failed := range []bool{false, true} {
		add(nil, failed)
		for _, first := range samples {
			for _, second := range samples {
				add([]string{first, second}, failed)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			lines := make([]string, random.IntN(10))
			for i := range lines {
				lines[i] = samples[random.IntN(len(samples))]
			}
			add(lines, random.IntN(2) != 0)
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-next-line", len(cases), &input) {
		if got != expected[i] {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, cases[i], got, expected[i])
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-next-line-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "cases.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TRACE_NEXT_LINE_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/next-line/testdata/next_line_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanNextLine", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched nextLine on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
