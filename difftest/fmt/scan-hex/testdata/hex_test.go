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

func specHex(text string, limit int, retain, whole bool) string {
	tag, offset, count := 0, 0, 0
	eof, valid := false, false
	var value byte
	var token []byte
	if retain {
		token = append(token, ':')
	}
	for {
		if count == limit || offset == len(text) {
			eof = count < limit
			if whole && count == 0 {
				tag = 1
			}
			break
		}
		high, n := utf8.DecodeRuneInString(text[offset:])
		candidate := [2]byte{'0', byte(high)}
		var decoded [1]byte
		if _, err := hex.Decode(decoded[:], candidate[:]); high >= utf8.RuneSelf || err != nil {
			break
		}
		offset += n
		count++
		if count == limit || offset == len(text) {
			tag, eof = 2, count < limit
			break
		}
		low, n := utf8.DecodeRuneInString(text[offset:])
		offset += n
		count++
		candidate = [2]byte{byte(high), byte(low)}
		if width, _ := hex.Decode(decoded[:], candidate[:]); low >= utf8.RuneSelf || width == 0 {
			tag = 3
			break
		}
		if !whole {
			value, valid = decoded[0], true
			break
		}
		token = append(token, decoded[0])
	}
	if whole {
		if tag == 0 && len(token) == 0 {
			tag = 4
		}
		return fmt.Sprintf("%d,%x,%d,%x,%t", tag, token, count, text[offset:], eof)
	}
	return fmt.Sprintf("%d,%d,%t,%d,%x,%t", tag, value, valid, count, text[offset:], eof)
}

func TestGoLeanFmtScanHex(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCAN_HEX_CASES"))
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
		text := string(data)
		want := specHex(text, limit, retain != 0, false) + "|" + specHex(text, limit, retain != 0, true)
		got := fmt.GoLeanFmtScanHex(text, limit, retain != 0, false) + "|" +
			fmt.GoLeanFmtScanHex(text, limit, retain != 0, true)
		if got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
