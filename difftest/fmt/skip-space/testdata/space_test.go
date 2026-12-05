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

func specSkipSpace(text string, limit, flags int) (failed bool, count int, unread string, eof bool) {
	offset := 0
	eof = flags&4 != 0
	for !eof && count < limit && offset < len(text) {
		r, n := utf8.DecodeRuneInString(text[offset:])
		if !unicode.IsSpace(r) {
			break
		}
		count++
		offset += n
		if r == '\n' {
			failed = flags&1 == 0
			eof = flags&2 != 0
			if failed {
				break
			}
		}
	}
	if !failed && count < limit && offset == len(text) {
		eof = true
	}
	return failed, count, text[offset:], eof
}

func TestGoLeanFmtSkipSpace(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SKIP_SPACE_CASES"))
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
		var limit, flags int
		if _, err := fmt.Sscan(input, &limit, &flags); err != nil {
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
		failed, count, unread, eof := specSkipSpace(string(data), limit, flags)
		space := fmt.Sprintf("%t,%d,%x,%t", failed, count, unread, eof)
		tag, token := 0, ":"
		switch {
		case failed:
			tag = 2
		case eof || count >= limit:
			tag = 1
		case strings.HasPrefix(unread, "%"):
			count++
			unread = unread[1:]
			token += "%"
		default:
			tag = 3
		}
		percent := fmt.Sprintf("%d,%d,%x,%t,%x", tag, count, unread, eof, token)
		want := space + "|" + percent
		got := fmt.GoLeanFmtSkipSpace(string(data), limit, flags) + "|" +
			fmt.GoLeanFmtScanPercent(string(data), limit, flags)
		if got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
