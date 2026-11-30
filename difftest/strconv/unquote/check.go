package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input string
	Quote byte
	Want  [2]string
}

type character struct {
	value rune
	multi bool
	tail  string
	ok    bool
}

var escapes = map[byte]rune{
	'a': '\a', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t', 'v': '\v', '\\': '\\',
}

func readChar(input string, quote byte) character {
	if input == "" || input[0] == quote && (quote == '"' || quote == '\'') {
		return character{}
	}
	read, width := utf8.DecodeRuneInString(input)
	if read != '\\' {
		return character{read, input[0] >= utf8.RuneSelf, input[width:], true}
	}
	if len(input) < 2 {
		return character{}
	}
	escape, tail := input[1], input[2:]
	if value, ok := escapes[escape]; ok {
		return character{value, false, tail, true}
	}
	if (escape == '\'' || escape == '"') && quote == escape {
		return character{rune(escape), false, tail, true}
	}
	digits, count, base := tail, 0, 16
	switch escape {
	case 'x':
		count = 2
	case 'u':
		count = 4
	case 'U':
		count = 8
	default:
		if escape < '0' || escape > '7' {
			return character{}
		}
		digits, count, base = input[1:], 3, 8
	}
	if len(digits) < count {
		return character{}
	}
	value, err := strconv.ParseUint(digits[:count], base, 32)
	multi := escape == 'u' || escape == 'U'
	if err != nil || multi && !utf8.ValidRune(rune(value)) || !multi && value > 255 {
		return character{}
	}
	return character{rune(value), multi, digits[count:], true}
}

func readLiteral(input string) (decoded, prefix, remaining string, ok bool) {
	if input == "" {
		return "", "", input, false
	}
	quote := input[0]
	rest := input[1:]
	if quote == '`' {
		body, remaining, closed := strings.Cut(rest, "`")
		if !closed {
			return "", "", input, false
		}
		return strings.ReplaceAll(body, "\r", ""), input[:len(input)-len(remaining)], remaining, true
	}
	if quote != '\'' && quote != '"' {
		return "", "", input, false
	}
	var body strings.Builder
	count := 0
	for rest != "" {
		if rest[0] == quote {
			return body.String(), input[:len(input)-len(rest)+1], rest[1:], true
		}
		if rest[0] == '\n' || quote == '\'' && count == 1 {
			break
		}
		c := readChar(rest, quote)
		if !c.ok {
			break
		}
		if c.multi {
			body.WriteRune(c.value)
		} else {
			body.WriteByte(byte(c.value))
		}
		rest = c.tail
		count++
	}
	return "", "", input, false
}

func publicResult(out string, err error) string {
	switch {
	case err == nil:
		return fmt.Sprintf("x%x", out)
	case err == strconv.ErrSyntax && out == "":
		return "syntax"
	default:
		log.Fatalf("unexpected literal outcome %q, %v", out, err)
		return ""
	}
}

func nativeChar(input string, quote byte) string {
	value, multi, tail, err := strconv.UnquoteChar(input, quote)
	if err == strconv.ErrSyntax && value == 0 && !multi && tail == "" {
		return "syntax 0 false x"
	}
	if err != nil {
		log.Fatalf("unexpected character error for %q: %d %t %q %v", input, value, multi, tail, err)
	}
	return fmt.Sprintf("%d %t x%x", value, multi, tail)
}

func main() {
	cases := []fixture{
		{Input: ""}, {Input: "''"}, {Input: "'a' trailing"}, {Input: "'ab'"},
		{Input: "`a\rb\xff\r`tail"}, {Input: "\"x\xffy\" rest"}, {Input: "'\xff'"},
		{Input: "\"\uFFFD\""}, {Input: "\"a\nb\""}, {Input: "\"a\\nb\""},
		{Input: "\"a\\\"b\"tail"}, {Input: "\\U80000000tail"},
	}
	for quote := range 256 {
		for _, input := range []string{"", "x", "'", "\"", "\\", "\\'", "\\\"", "\\a", "\\v", "\\0",
			"\\000", "\\377tail", "\\400", "\\378", "\\x00tail", "\\xFF", "\\xgF", "\\u0041tail",
			"\\ud800", "\\U00010000tail", "\\U0010ffff", "\\U00110000", "\\Uffffffff", "éx", "\xffx",
		} {
			cases = append(cases, fixture{Input: input, Quote: byte(quote)})
		}
	}
	for a := range 256 {
		for b := range 256 {
			cases = append(cases, fixture{Input: string([]byte{byte(a), byte(b)}), Quote: byte(a)})
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			const alphabet = "ab01289xUu\"'`\\\x00\r\n\xff"
			raw := make([]byte, random.Intn(17))
			for j := range raw {
				raw[j] = alphabet[random.Intn(len(alphabet))]
			}
			quote := []byte{0, '"', '\'', '`'}[i%4]
			if quote != 0 && i%3 == 0 {
				raw = append(append([]byte{quote}, raw...), quote)
			}
			cases = append(cases, fixture{Input: string(raw), Quote: quote})
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, c.Quote)
		for i := range len(c.Input) {
			fmt.Fprint(&input, " ", c.Input[i])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-unquote")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-strconv-unquote", len(cases), &input) {
		c := cases[i]
		expectedChar := "syntax 0 false x"
		if char := readChar(c.Input, c.Quote); char.ok {
			expectedChar = fmt.Sprintf("%d %t x%x", char.value, char.multi, char.tail)
		}
		decoded, prefix, remaining, valid := readLiteral(c.Input)
		wantPrefix, wantWhole := "syntax", "syntax"
		failure := fmt.Sprintf("syntax x%x", c.Input)
		c.Want = [2]string{failure, failure}
		if valid {
			wantPrefix = fmt.Sprintf("x%x", prefix)
			if remaining == "" {
				wantWhole = fmt.Sprintf("x%x", decoded)
			}
			c.Want = [2]string{fmt.Sprintf("x%x x%x", prefix, remaining), fmt.Sprintf("x%x x%x", decoded, remaining)}
		}
		if got := nativeChar(c.Input, c.Quote); got != expectedChar {
			log.Fatalf("input %q, quote %d: Go character got %q, want %q", c.Input, c.Quote, got, expectedChar)
		}
		if got := publicResult(strconv.QuotedPrefix(c.Input)); got != wantPrefix {
			log.Fatalf("input %q: Go quoted prefix got %q, want %q", c.Input, got, wantPrefix)
		}
		if got := publicResult(strconv.Unquote(c.Input)); got != wantWhole {
			log.Fatalf("input %q: Go unquote got %q, want %q", c.Input, got, wantWhole)
		}
		want := strings.Join([]string{expectedChar, wantPrefix, wantWhole, c.Want[0], c.Want[1]}, "|")
		if lean != want {
			log.Fatalf("input %q, quote %d: Lean got %q, want %q", c.Input, c.Quote, lean, want)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_UNQUOTE", file.Name()))
	must(check.TestInPackage("strconv", "TestGoLeanUnquote",
		"difftest/strconv/unquote/testdata/export_test.go",
		"difftest/strconv/unquote/testdata/unquote_test.go"))
	fmt.Printf("%d cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
