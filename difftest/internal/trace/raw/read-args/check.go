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
	Input  string
	Names  []string
	Values []uint64
	Code   int
	Error  string
}

func spec(input string, names []string) testCase {
	tc := testCase{Input: input, Names: names}
	var values []uint64
	for _, name := range names {
		line := strings.TrimLeftFunc(input, unicode.IsSpace)
		end := strings.IndexFunc(line, func(r rune) bool { return r == '#' || unicode.IsSpace(r) })
		if end < 0 {
			end = len(line)
		}
		token := line[:end]
		if token == "" {
			tc.Code, tc.Error = 1, "no argument"
			return tc
		}
		key, value, found := strings.Cut(token, "=")
		if !found {
			tc.Code, tc.Error = 2, fmt.Sprintf("malformed argument: %q", token)
			return tc
		}
		number, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			tc.Code, tc.Error = 3, fmt.Sprintf("failed to parse argument value %q for arg %q", value, key)
			return tc
		}
		if key != name {
			tc.Code, tc.Error = 4, fmt.Sprintf("expected argument %q, but got %q", name, key)
			return tc
		}
		values = append(values, number)
		input = line[end:]
	}
	if strings.TrimSpace(input) != "" {
		tc.Code, tc.Error = 5, fmt.Sprintf("encountered unexpected non-space at the end of an event: %q", input)
		return tc
	}
	tc.Values = values
	return tc
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(line string, names []string) {
		fmt.Fprint(&input, "0")
		for i := range len(line) {
			fmt.Fprintf(&input, " %d", line[i])
		}
		fmt.Fprint(&input, " -2")
		for _, name := range names {
			for i := range len(name) {
				fmt.Fprintf(&input, " %d", name[i])
			}
			fmt.Fprint(&input, " -1")
		}
		fmt.Fprintln(&input)
		cases = append(cases, spec(line, names))
	}
	for _, line := range []string{"", "\u2007", "#", "a=0", "a=0 b=18446744073709551615", "a=0 b=18446744073709551616", "a=0 b", "a=0 b=1#comment", "=1", "λ=2"} {
		for _, names := range [][]string{nil, {"a"}, {"a", "b"}, {"b", "a"}, {""}, {"λ"}} {
			add(line, names)
		}
	}
	keys := []string{"a", "b", "λ", ""}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var line strings.Builder
			names := make([]string, random.IntN(6))
			for i := range names {
				key := keys[random.IntN(len(keys))]
				names[i] = key
				line.WriteString("\u2007" + key)
				n := strconv.FormatUint(random.Uint64(), 10)
				switch random.IntN(11) {
				case 0:
					names[i] += "x"
				case 1:
					n += "00"
				case 2:
					line.WriteString("!")
					continue
				}
				line.WriteString("=" + n)
			}
			if random.IntN(4) == 0 {
				line.WriteString(" #tail")
			}
			add(line.String(), names)
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-read-args", len(cases), &input) {
		tc := cases[i]
		var want string
		if tc.Code != 0 {
			want = fmt.Sprintf("error %d", tc.Code)
		} else {
			var result strings.Builder
			result.WriteString("ok")
			for _, value := range tc.Values {
				fmt.Fprintf(&result, " %d", value)
			}
			want = result.String()
		}
		if got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-read-args-")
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
	if err := os.Setenv("GOLEAN_TRACE_READ_ARGS_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/read-args/testdata/read_args_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanReadArgs", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched readArgs on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
