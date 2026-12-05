package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func specQuotedString(text string, limit int, retain bool) string {
	count, offset := 0, 0
	eof := false
	var token strings.Builder
	if retain {
		token.WriteByte(':')
	}
	reader := strings.NewReader(text)
	read := func() (rune, bool) {
		if count == limit {
			return 0, false
		}
		r, n, err := reader.ReadRune()
		if err != nil {
			eof = true
			return 0, false
		}
		count++
		offset += n
		return r, true
	}
	outcome := func(tag int, result string) string {
		return fmt.Sprintf("%d,%x,%x,%d,%x,%t", tag, result, token.String(), count, text[offset:], eof)
	}
	quote, ok := read()
	if !ok {
		return outcome(1, "")
	}
	if quote != '`' && quote != '"' {
		return outcome(3, "")
	}
	if quote == '"' {
		token.WriteRune(quote)
	}
	for {
		r, ok := read()
		if !ok {
			return outcome(2, "")
		}
		if r == quote {
			if quote == '`' {
				return outcome(0, token.String())
			}
			token.WriteRune(r)
			result, err := strconv.Unquote(token.String())
			if err != nil {
				return outcome(4, "")
			}
			return outcome(0, result)
		}
		token.WriteRune(r)
		if quote == '"' && r == '\\' {
			escaped, ok := read()
			if !ok {
				return outcome(2, "")
			}
			token.WriteRune(escaped)
		}
	}
}

func TestGoLeanFmtQuotedString(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_QUOTED_STRING_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, output, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing Lean output", i)
		}
		var limit, retain int
		if _, err := fmt.Sscan(input, &limit, &retain); err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(input)[2:]
		data := make([]byte, len(fields))
		for j, field := range fields {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(b)
		}
		want := specQuotedString(string(data), limit, retain != 0)
		if got := fmt.GoLeanFmtQuotedString(string(data), limit, retain != 0); got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
