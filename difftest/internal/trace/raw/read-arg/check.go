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
	Input []byte
	Name  []byte
	Value uint64
	Rest  []byte
	Code  int
	Error string
}

func spec(input string) testCase {
	tc := testCase{Input: []byte(input), Rest: []byte(input)}
	fields := strings.FieldsFunc(input, func(r rune) bool { return r == '#' || unicode.IsSpace(r) })
	trimmed := strings.TrimLeftFunc(input, unicode.IsSpace)
	if len(fields) == 0 || strings.HasPrefix(trimmed, "#") {
		tc.Code, tc.Error = 1, "no argument"
		return tc
	}
	token := fields[0]
	name, value, found := strings.Cut(token, "=")
	if !found {
		tc.Code, tc.Error = 2, fmt.Sprintf("malformed argument: %q", token)
		return tc
	}
	tc.Name = []byte(name)
	var err error
	tc.Value, err = strconv.ParseUint(value, 10, 64)
	if err != nil {
		tc.Code, tc.Error = 3, fmt.Sprintf("failed to parse argument value %q for arg %q", value, name)
	} else {
		tc.Rest = []byte(trimmed[len(token):])
	}
	return tc
}

func render(part []byte) string {
	fields := make([]string, len(part))
	for i, b := range part {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(s string) {
		cases = append(cases, spec(s))
		input.WriteByte('0')
		for i := range len(s) {
			fmt.Fprintf(&input, " %d", s[i])
		}
		input.WriteByte('\n')
	}
	for _, s := range []string{"", "#", "  # comment", "x", "x#comment", "=0", "==0", " x=1 #comment", " x=", "x=+1", "x=-1", "x=1_2", "x=0x1", "x=18446744073709551615", "x=18446744073709551616", "x=18446744073709551616x", "x=0001", "λ=42\u3000z", "\xff=42", "x=1\xff"} {
		add(s)
	}
	names := []string{"", "id", "λ", "\xff", "#", "x=y"}
	prefixes := []string{"", "# ", "\t", "\u2007"}
	suffixes := []string{"", " ", "# tail", "\u00a0λ", "\xff"}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			value := strconv.FormatUint(random.Uint64(), 10)
			switch random.IntN(5) {
			case 0:
				value += "0"
			case 1:
				value = "0" + value
			case 2:
				value = "+" + value
			}
			add(prefixes[random.IntN(len(prefixes))] + names[random.IntN(len(names))] + "=" + value + suffixes[random.IntN(len(suffixes))])
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-read-arg", len(cases), &input) {
		tc := cases[i]
		if want := fmt.Sprintf("%s|%d|%s|%d", render(tc.Name), tc.Value, render(tc.Rest), tc.Code); got != want {
			return fmt.Errorf("case %d, input %q: Lean returned %q, want %q", i, tc.Input, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-read-arg-")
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
	if err := os.Setenv("GOLEAN_TRACE_READ_ARG_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/read-arg/testdata/read_arg_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanReadArg", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched the argument parse on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
