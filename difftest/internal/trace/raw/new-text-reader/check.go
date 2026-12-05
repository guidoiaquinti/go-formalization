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
	Input   string
	Failed  bool
	Code    int
	Version uint32
	Rest    []string
	Error   string
}

func spec(lines []string, failed bool) testCase {
	tc := testCase{Failed: failed}
	if len(lines) > 0 {
		tc.Input = strings.Join(lines, "\r\n") + "\r\n"
	}
	for i, line := range lines {
		trimmed := strings.TrimLeftFunc(line, unicode.IsSpace)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		tc.Rest = lines[i+1:]
		fields := strings.FieldsFunc(trimmed, func(r rune) bool { return r == '#' || unicode.IsSpace(r) })
		if fields[0] != "Trace" {
			tc.Code, tc.Error = 3, "failed to parse header"
			return tc
		}
		versionAndTail := strings.TrimLeftFunc(trimmed[len("Trace"):], unicode.IsSpace)
		if len(fields) < 2 || strings.HasPrefix(versionAndTail, "#") || !strings.HasPrefix(fields[1], "Go1.") {
			tc.Code, tc.Error = 4, "failed to parse header Go version"
			return tc
		}
		raw, err := strconv.ParseUint(strings.TrimPrefix(fields[1], "Go1."), 10, 64)
		if err != nil {
			tc.Code, tc.Error = 5, fmt.Sprintf("failed to parse header Go version: %v", err)
			return tc
		}
		tc.Version = uint32(raw)
		switch tc.Version {
		case 11, 19, 21, 22, 23, 25, 26:
		default:
			tc.Code, tc.Error = 6, fmt.Sprintf("unknown or unsupported Go version 1.%d", tc.Version)
			return tc
		}
		if tail := versionAndTail[len(fields[1]):]; strings.TrimSpace(tail) != "" {
			tc.Code, tc.Error = 7, fmt.Sprintf("encountered unexpected non-space at the end of the header: %q", tail)
		}
		return tc
	}
	tc.Code = 1
	if failed {
		tc.Code = 2
	}
	return tc
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(lines []string, failed bool) {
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
		cases = append(cases, spec(lines, failed))
	}
	for _, failed := range []bool{false, true} {
		add(nil, failed)
		for _, line := range []string{"", "# comment", "Trace", "Trace # Go1.26", "Trace#Go1.26", "trace Go1.26", "Trace Go1.", "Trace Go1.+26", "Trace Go1.4294967322", "Trace Go1.18446744073709551616", "Trace Go1.26 #x", "Trace Go1.26\u3000", "Trace Go1.11", "Trace Go1.19", "Trace Go1.21", "Trace Go1.22", "Trace Go1.23", "Trace Go1.25", "Trace Go1.26"} {
			add([]string{"\u2007# prefix", line, "tail"}, failed)
			add([]string{line}, failed)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			version := random.Uint64()
			if i%2 == 0 {
				version %= 32
			}
			starts := []string{"Trace Go1.", "Trace\u2007Go1.", "Trace Go2.", "trace Go1.", "Trace Go1."}
			ends := []string{"", " ", "\u3000", "#comment", " extra"}
			header := starts[random.IntN(len(starts))] + strconv.FormatUint(version, 10) + ends[random.IntN(len(ends))]
			add([]string{"", "# skipped", header, "body"}, random.IntN(2) != 0)
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-new-text-reader", len(cases), &input) {
		tc := cases[i]
		if want := fmt.Sprintf("%d %d %d", tc.Code, tc.Version, len(tc.Rest)); got != want {
			return fmt.Errorf("case %d input %q: Lean returned %q, want %q", i, tc.Input, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-new-text-reader-")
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
	if err := os.Setenv("GOLEAN_TRACE_NEW_TEXT_READER_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/new-text-reader/testdata/new_text_reader_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanNewTextReader", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched NewTextReader on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
