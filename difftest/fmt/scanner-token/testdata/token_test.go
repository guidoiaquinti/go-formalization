package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func specToken(text string, limit, flags, mode int, initial string) string {
	offset, count := 0, 0
	eof, failed := flags&8 != 0, false
	skipping := flags&1 != 0
	var token strings.Builder
	token.WriteString(initial)
	for !eof && count < limit && offset < len(text) {
		r, n := utf8.DecodeRuneInString(text[offset:])
		space := unicode.IsSpace(r)
		if skipping && space {
			count++
			offset += n
			if r == '\n' {
				eof = flags&4 != 0
				failed = flags&2 == 0
				if failed {
					break
				}
			}
			continue
		}
		skipping = false
		accept := []bool{!space, r >= '0' && r <= '9', true, r == utf8.RuneError}[mode]
		if !accept {
			break
		}
		token.WriteRune(r)
		count++
		offset += n
		eof = r == '\n' && flags&4 != 0
	}
	if !failed && count < limit && offset == len(text) {
		eof = true
	}
	return fmt.Sprintf("%t,%d,%x,%x,%t", failed, count, token.String(), text[offset:], eof)
}

func TestGoLeanFmtScannerToken(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCANNER_TOKEN_CASES"))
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
		var limit, flags, mode int
		if _, err := fmt.Sscan(input, &limit, &flags, &mode); err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(input)[3:]
		data := make([]byte, len(fields))
		for j, field := range fields {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(b)
		}
		text := string(data)
		want := specToken(text, limit, flags, mode, ":") + "|" + specToken(text, limit, flags, mode, "")
		got := fmt.GoLeanFmtScannerToken(text, limit, flags, mode, false) + "|" +
			fmt.GoLeanFmtScannerToken(text, limit, flags, mode, true)
		if got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
