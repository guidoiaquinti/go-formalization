package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func floatPrefix(text string, limit int, eof bool) (int, bool) {
	offset := 0
	take := func(allowed string) bool {
		if eof || offset == limit {
			return false
		}
		if offset == len(text) {
			eof = true
			return false
		}
		if strings.IndexByte(allowed, text[offset]) < 0 {
			return false
		}
		offset++
		return true
	}
	if take("nN") && take("aA") && take("nN") {
		return offset, eof
	}
	take("+-")
	if take("iI") && take("nN") && take("fF") {
		return offset, eof
	}
	const decimal = "0123456789_"
	digits, exponent := decimal, "eEpP"
	if take("0") && take("xX") {
		digits, exponent = "0123456789aAbBcCdDeEfF_", "pP"
	}
	for take(digits) {
	}
	if take(".") {
		for take(digits) {
		}
	}
	if take(exponent) {
		take("+-")
		for take(decimal) {
		}
	}
	return offset, eof
}

func specComplexTokens(text string, limit int, eof bool) string {
	offset := 0
	token := ":"
	take := func(allowed string) bool {
		if eof || offset == limit {
			return false
		}
		if offset == len(text) {
			eof = true
			return false
		}
		if strings.IndexByte(allowed, text[offset]) < 0 {
			return false
		}
		token += text[offset : offset+1]
		offset++
		return true
	}
	float := func() string {
		n, done := floatPrefix(text[offset:], limit-offset, eof)
		token = text[offset : offset+n]
		offset += n
		eof = done
		return token
	}
	outcome := func(failed bool, real, imag string) string {
		return fmt.Sprintf("%t,%x,%x,%x,%d,%x,%t", failed, real, imag, token, offset, text[offset:], eof)
	}
	paren := take("(")
	real := float()
	token = ""
	if !take("+-") {
		return outcome(true, "", "")
	}
	sign := token
	imag := float()
	if !take("i") || (paren && !take(")")) {
		return outcome(true, "", "")
	}
	return outcome(false, real, sign+imag)
}

func TestGoLeanFmtFloatToken(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_FLOAT_TOKEN_CASES"))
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
		var limit, eof int
		if _, err := fmt.Sscan(input, &limit, &eof); err != nil {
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
		text := string(data)
		n, done := floatPrefix(text, limit, eof != 0)
		want := fmt.Sprintf("%x,%d,%x,%t", text[:n], n, text[n:], done) + "|" +
			specComplexTokens(text, limit, eof != 0)
		got := fmt.GoLeanFmtFloatToken(text, limit, eof != 0) + "|" +
			fmt.GoLeanFmtComplexTokens(text, limit, eof != 0)
		if got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
