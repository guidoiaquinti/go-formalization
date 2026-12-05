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

var quotedDiagnostics = map[string]int{
	"invalid character NUL":  1,
	"invalid UTF-8 encoding": 2,
	"invalid char escape":    3,
	"literal not terminated": 4,
	"invalid char literal":   5,
	"comment not terminated": 6,
}

func TestGoLeanScannerQuotedTokens(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SCANNER_QUOTED_TOKENS_CASES"))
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
		fields := strings.SplitN(input, " ", 3)
		var mode int
		var delimiter rune
		if _, err := fmt.Sscan(input, &mode, &delimiter); err != nil {
			t.Fatal(err)
		}
		data, err := hex.DecodeString(fields[2])
		if err != nil {
			t.Fatal(err)
		}
		var s Scanner
		s.Init(bytes.NewReader(data))
		var events []string
		s.Error = func(_ *Scanner, message string) {
			code := quotedDiagnostics[message]
			if code == 0 {
				t.Fatalf("case %d: unexpected callback %q", i, message)
			}
			events = append(events, strconv.Itoa(code))
		}
		var result int
		switch mode {
		case 0:
			result = int(s.scanEscape(delimiter))
		case 1:
			result = s.scanString(delimiter)
		case 2:
			s.scanRawString()
		case 3:
			s.scanChar()
		case 4:
			result = int(s.scanComment(delimiter))
		default:
			t.Fatalf("case %d: invalid mode %d", i, mode)
		}
		log := strings.Join(events, ",")
		var rest []string
		for r := s.next(); r != EOF; r = s.next() {
			rest = append(rest, strconv.Itoa(int(r)))
		}
		got := fmt.Sprintf("%d|%s|%s", result, log, strings.Join(rest, ","))
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
