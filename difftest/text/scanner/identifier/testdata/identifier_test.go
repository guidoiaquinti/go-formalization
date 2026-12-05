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

func TestGoLeanScannerIdentifier(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SCANNER_IDENTIFIER_CASES"))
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
		fields := strings.SplitN(input, " ", 5)
		var mode, custom, index int
		var ch rune
		if _, err := fmt.Sscan(input, &mode, &custom, &ch, &index); err != nil {
			t.Fatal(err)
		}
		data, err := hex.DecodeString(fields[4])
		if err != nil {
			t.Fatal(err)
		}
		var s Scanner
		s.Init(bytes.NewReader(data))
		var events, calls []string
		if custom != 0 {
			s.IsIdentRune = func(r rune, p int) bool {
				calls = append(calls, fmt.Sprintf("%d:%d", r, p))
				return custom == 1 && (r == '-' || p%3 != 0 && r != 0)
			}
		}
		s.Error = func(_ *Scanner, message string) {
			switch message {
			case "invalid character NUL":
				events = append(events, "1")
			case "invalid UTF-8 encoding":
				events = append(events, "2")
			default:
				t.Fatalf("case %d: unexpected callback %q", i, message)
			}
		}
		var got string
		if mode == 0 {
			ok := s.isIdentRune(ch, index)
			if len(calls) > 0 && (len(calls) != 1 || calls[0] != fmt.Sprintf("%d:%d", ch, index)) {
				t.Fatalf("case %d: wrong predicate arguments %v", i, calls)
			}
			got = fmt.Sprintf("%t|%t", ok, len(calls) != 0)
		} else {
			ch = s.scanIdentifier()
			log := strings.Join(events, ",")
			var rest []string
			for r := s.next(); r != EOF; r = s.next() {
				rest = append(rest, strconv.Itoa(int(r)))
			}
			got = fmt.Sprintf("%d|%s|%s|%s", ch, strings.Join(calls, ","), log, strings.Join(rest, ","))
		}
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
