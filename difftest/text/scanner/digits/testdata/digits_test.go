package scanner

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanScannerDigits(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SCANNER_DIGITS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, want, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing expected state", i)
		}
		prefix, raw, _ := strings.Cut(input, " ")
		for range 4 {
			_, raw, _ = strings.Cut(raw, " ")
		}
		data, err := hex.DecodeString(raw)
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		var mode, base, n int
		var invalid, ch rune
		if _, err := fmt.Sscan(input, &mode, &base, &n, &invalid, &ch); err != nil {
			t.Fatalf("case %d (%s): %v", i, prefix, err)
		}
		var s Scanner
		s.Init(bytes.NewReader(data))
		var events []string
		s.Error = func(_ *Scanner, message string) {
			switch message {
			case "invalid character NUL":
				events = append(events, "1")
			case "invalid UTF-8 encoding":
				events = append(events, "2")
			case "invalid char escape":
				events = append(events, "3")
			default:
				t.Fatalf("case %d: unexpected callback %q", i, message)
			}
		}
		var flags int
		if mode == 0 {
			ch, flags = s.digits(ch, base, &invalid)
		} else {
			ch = s.scanDigits(ch, base, n)
		}
		if s.ErrorCount != len(events) {
			t.Fatalf("case %d: wrong error count %d", i, s.ErrorCount)
		}
		log := strings.Join(events, ",")
		var rest []string
		for r := s.next(); r != EOF; r = s.next() {
			rest = append(rest, strconv.Itoa(int(r)))
		}
		got := fmt.Sprintf("%d|%d|%d|%s|%s", ch, invalid, flags, log, strings.Join(rest, ","))
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
