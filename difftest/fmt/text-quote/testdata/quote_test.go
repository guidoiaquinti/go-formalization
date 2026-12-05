package fmt_test

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func specTextQuote(text string, width, prec, flags int) string {
	if flags&2 != 0 {
		for i := range text {
			if prec == 0 {
				text = text[:i]
				break
			}
			prec--
		}
	}
	var literal string
	switch {
	case flags&16 != 0 && strconv.CanBackquote(text):
		literal = "`" + text + "`"
	case flags&32 != 0:
		literal = strconv.QuoteToASCII(text)
	default:
		literal = strconv.Quote(text)
	}
	padding := width - utf8.RuneCountInString(literal)
	switch {
	case flags&1 == 0 || padding <= 0:
		return ":" + literal
	case flags&4 != 0:
		return ":" + literal + strings.Repeat(" ", padding)
	case flags&8 != 0:
		return ":" + strings.Repeat("0", padding) + literal
	default:
		return ":" + strings.Repeat(" ", padding) + literal
	}
}

func TestGoLeanFmtTextQuote(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_TEXT_QUOTE_CASES"))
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
		fields := strings.SplitN(input, " ", 4)
		var width, prec, flags int
		if _, err := fmt.Sscan(input, &width, &prec, &flags); err != nil {
			t.Fatal(err)
		}
		data, err := hex.DecodeString(fields[3])
		if err != nil {
			t.Fatal(err)
		}
		want := specTextQuote(string(data), width, prec, flags)
		got := fmt.GoLeanFmtTextQuote(string(data), width, prec, flags)
		if got != want || output != hex.EncodeToString([]byte(want)) {
			t.Fatalf("case %d (%s): Go %x, Lean %s, expected %x", i, input, got, output, want)
		}
		if flags&16 != 0 && strings.HasPrefix(strings.TrimLeft(want[1:], " 0"), "`") {
			if got != fmt.GoLeanFmtTextQuote(string(data), width, prec, flags^32) {
				t.Fatalf("case %d (%s): plus changed the eligible raw literal", i, input)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
