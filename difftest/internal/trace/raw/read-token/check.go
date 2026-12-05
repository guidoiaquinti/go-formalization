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
	Token []byte
	Rest  []byte
}

func spec(input string) (string, string) {
	trimmed := strings.TrimLeftFunc(input, unicode.IsSpace)
	if strings.HasPrefix(trimmed, "#") {
		return "", ""
	}
	end := strings.IndexFunc(trimmed, func(r rune) bool { return r == '#' || unicode.IsSpace(r) })
	if end < 0 {
		return trimmed, ""
	}
	return trimmed[:end], trimmed[end:]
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
		token, rest := spec(s)
		cases = append(cases, testCase{[]byte(s), []byte(token), []byte(rest)})
		input.WriteByte('0')
		for i := range len(s) {
			fmt.Fprintf(&input, " %d", s[i])
		}
		input.WriteByte('\n')
	}
	for _, s := range []string{"", "#", "  # comment", "x#comment", " x #comment", "  ", "\u200Bx", "\xff\u3000z", "\xe2\x80", "\xef\xbf\xbd"} {
		add(s)
	}
	for b := range 256 {
		add(string([]byte{byte(b)}))
	}
	for _, space := range "\t\n\v\f\r \u0085\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000" {
		add(string(space) + "# ignored")
		add(string(space) + "λ" + string(space) + "🐈")
	}
	prefixes := []string{"", "# ", "\t", "\u2007", "🐈", "\xff"}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			part := make([]byte, random.IntN(33))
			for i := range part {
				part[i] = byte(random.Uint32())
			}
			add(prefixes[random.IntN(len(prefixes))] + string(part) + prefixes[random.IntN(len(prefixes))])
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-read-token", len(cases), &input) {
		tc := cases[i]
		if want := render(tc.Token) + "|" + render(tc.Rest); got != want {
			return fmt.Errorf("case %d, input %q: Lean returned %q, want %q", i, tc.Input, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-read-token-")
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
	if err := os.Setenv("GOLEAN_TRACE_READ_TOKEN_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/read-token/testdata/read_token_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanReadToken", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched the token split on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
