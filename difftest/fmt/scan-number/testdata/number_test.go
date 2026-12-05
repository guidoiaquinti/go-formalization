package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func specScanNumber(text, allowed, token string, limit int, have bool) string {
	count, offset := 0, 0
	for count < limit && offset < len(text) {
		r, n := utf8.DecodeRuneInString(text[offset:])
		if !strings.ContainsRune(allowed, r) {
			break
		}
		token += string(r)
		count++
		offset += n
	}
	tag := 0
	if !have && count == 0 {
		tag = 2
		if limit == 0 || text == "" {
			tag = 1
		}
	}
	return fmt.Sprintf("%d,%d,%x,%x,%t", tag, count, token, text[offset:], count < limit && offset == len(text))
}

func TestGoLeanFmtScanNumber(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCAN_NUMBER_CASES"))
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
		var limit, have, length, allowedLength int
		if _, err := fmt.Sscan(input, &limit, &have, &length, &allowedLength); err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(input)[4:]
		bytes := make([]byte, len(fields))
		for j, field := range fields {
			value, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			bytes[j] = byte(value)
		}
		text, allowed, token := string(bytes[:length]), string(bytes[length:length+allowedLength]), string(bytes[length+allowedLength:])
		want := specScanNumber(text, allowed, token, limit, have != 0)
		if got := fmt.GoLeanFmtScanNumber(text, allowed, token, limit, have != 0); got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
