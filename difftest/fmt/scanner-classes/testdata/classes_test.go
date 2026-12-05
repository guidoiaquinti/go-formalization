package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

func TestGoLeanFmtScannerClasses(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCANNER_CLASSES_CASES"))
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
		fields := strings.Fields(input)
		n, err := strconv.ParseInt(fields[0], 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		bytes := make([]byte, len(fields)-1)
		for j := range bytes {
			value, err := strconv.ParseUint(fields[j+1], 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			bytes[j] = byte(value)
		}
		r, text := rune(n), string(bytes)
		space := r < 65536 && unicode.IsSpace(rune(uint16(r)))
		index := strings.IndexRune(text, r)
		marker := strings.ContainsAny(text, "xX")
		digit := strings.IndexRune("0123456789abcdef", unicode.ToLower(r))
		// Only the ASCII spellings are hexadecimal digits.
		if r > unicode.MaxASCII || r < 0 {
			digit = -1
		}
		want := fmt.Sprintf("%t,%t,%d,%t,%d,%t", space, !space, index, marker, digit, digit >= 0)
		ws, nws, idx, has, hex, valid := fmt.GoLeanFmtScannerClasses(r, text)
		got := fmt.Sprintf("%t,%t,%d,%t,%d,%t", ws, nws, idx, has, hex, valid)
		if got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
