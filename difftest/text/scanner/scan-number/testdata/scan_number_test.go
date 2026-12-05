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

var diagnosticCodes = map[string]int{
	"invalid character NUL":                        1,
	"invalid UTF-8 encoding":                       2,
	"invalid radix point in octal literal":         12,
	"invalid radix point in binary literal":        13,
	"decimal literal has no digits":                20,
	"hexadecimal literal has no digits":            21,
	"octal literal has no digits":                  22,
	"binary literal has no digits":                 23,
	"'E' exponent requires decimal mantissa":       30,
	"'e' exponent requires decimal mantissa":       31,
	"'P' exponent requires hexadecimal mantissa":   32,
	"'p' exponent requires hexadecimal mantissa":   33,
	"exponent has no digits":                       34,
	"hexadecimal mantissa requires a 'p' exponent": 35,
	"'_' must separate successive digits":          36,
}

func numericDiagnostic(message string) int {
	if code := diagnosticCodes[message]; code != 0 {
		return code
	}
	for prefix, name := range []string{"decimal literal", "hexadecimal literal", "octal literal", "binary literal"} {
		for digit := '0'; digit <= '9'; digit++ {
			if message == fmt.Sprintf("invalid digit %q in %s", digit, name) {
				return 100 + 10*prefix + int(digit-'0')
			}
		}
	}
	return 0
}

func TestGoLeanScannerScanNumber(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SCANNER_SCAN_NUMBER_CASES"))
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
		fields := strings.SplitN(input, " ", 4)
		var dot, floats int
		var first rune
		if _, err := fmt.Sscan(input, &dot, &floats, &first); err != nil {
			t.Fatal(err)
		}
		tail, err := hex.DecodeString(fields[3])
		if err != nil {
			t.Fatal(err)
		}
		var data []byte
		if dot == 1 {
			data = append(data, '.')
		}
		data = append(data, byte(first))
		data = append(data, tail...)
		var s Scanner
		s.Init(bytes.NewReader(data))
		var events []string
		s.Error = func(_ *Scanner, message string) {
			code := numericDiagnostic(message)
			if code == 0 {
				t.Fatalf("case %d: unexpected callback %q", i, message)
			}
			events = append(events, strconv.Itoa(code))
		}
		if floats == 0 {
			s.Mode &^= ScanFloats
		}
		if dot == 1 {
			s.next()
		}
		ch := s.next()
		s.tokPos = 0
		token, ch := s.scanNumber(ch, dot == 1)
		if token != Int && token != Float {
			t.Fatalf("case %d: unexpected token %d", i, token)
		}
		log := strings.Join(events, ",")
		var rest []string
		for r := s.next(); r != EOF; r = s.next() {
			rest = append(rest, strconv.Itoa(int(r)))
		}
		got := fmt.Sprintf("%t|%d|%s|%s", token == Float, ch, log, strings.Join(rest, ","))
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
