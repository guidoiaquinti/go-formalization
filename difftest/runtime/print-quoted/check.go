package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Value []byte
	Want  string
}

func diagnosticQuote(value string) string {
	var out strings.Builder
	out.WriteByte('"')
	for len(value) != 0 {
		r, n := utf8.DecodeRuneInString(value)
		switch {
		case r == utf8.RuneError && n == 1:
			fmt.Fprintf(&out, "\\x%02x", value[0])
		case r == '\n':
			out.WriteString(`\n`)
		case r == '\r':
			out.WriteString(`\r`)
		case r == '\t':
			out.WriteString(`\t`)
		case r == '"' || r == '\\':
			out.WriteByte('\\')
			out.WriteRune(r)
		case ' ' <= r && r <= '~':
			out.WriteRune(r)
		case r < 127:
			fmt.Fprintf(&out, "\\x%02x", r)
		case r < 65536:
			fmt.Fprintf(&out, "\\u%04x", r)
		default:
			fmt.Fprintf(&out, "\\U%08x", r)
		}
		value = value[n:]
	}
	out.WriteByte('"')
	return out.String()
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-print-quoted-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(value []byte) error {
		fmt.Fprint(&wire, len(value))
		for _, b := range value {
			fmt.Fprintf(&wire, " %d", b)
		}
		fmt.Fprintln(&wire)
		want := diagnosticQuote(string(value))
		wants = append(wants, want)
		return enc.Encode(fixture{value, want})
	}
	for _, value := range []string{"", "\x00a\x00", "multi\nline\r\n\t", "日本語🙂", " leading and trailing ", "\xef\xbf\xbd\xff", "\x7e\x7f\u0080\uffff\U00010000\U0010ffff", "\xc0\x80\xed\xa0\x80\xf4\x90\x80\x80", string([]byte{92, 34, 34})} {
		if err := add([]byte(value)); err != nil {
			return err
		}
	}
	for i := range 256 {
		if err := add([]byte{byte(i)}); err != nil {
			return err
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			value := make([]byte, rng.IntN(33))
			for i := range value {
				value[i] = byte(rng.Uint64())
			}
			if err := add(value); err != nil {
				return err
			}
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_PRINT_QUOTED", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_PRINT_QUOTED")
	const dir = "difftest/runtime/print-quoted/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintQuoted", dir+"print_quoted_test.go", dir+"capture_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-print-quoted", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean emitted %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d raw byte sequences.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
