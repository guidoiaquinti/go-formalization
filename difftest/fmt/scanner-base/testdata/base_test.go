package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

const (
	dec = "0123456789"
	oct = "01234567"
	hex = "0123456789aAbBcCdDeEfF"
)

func errVerb(verb rune, kind string) string {
	return fmt.Sprintf("%x", "bad verb '%"+string(verb)+"' for "+kind)
}

func specBasePrefix(text string) string {
	digits, length := dec, 0
	if strings.HasPrefix(text, "0") {
		digits, length = oct, 1
		if len(text) > 1 {
			switch text[1] {
			case 'b', 'B':
				digits, length = "01", 2
			case 'o', 'O':
				length = 2
			case 'x', 'X':
				digits, length = hex, 2
			}
		}
	}
	eof := text == "" || text == "0"
	return fmt.Sprintf("0,%s_,%t,%x,%d,%x,%t", digits, length != 0, text[:length], length, text[length:], eof)
}

func TestGoLeanFmtScannerBase(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCANNER_BASE_CASES"))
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
		var verb rune
		var length int
		if _, err := fmt.Sscan(input, &verb, &length); err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(input)[2:]
		data := make([]byte, len(fields))
		for j, field := range fields {
			value, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(value)
		}
		text, allowed := string(data[:length]), string(data[length:])
		accepted := "true"
		if !strings.ContainsRune(allowed, verb) {
			accepted = errVerb(verb, "type")
		}
		base := errVerb(verb, "integer")
		switch verb {
		case 'b':
			base = "2,01"
		case 'd', 'v':
			base = "10," + dec
		case 'o':
			base = "8," + oct
		case 'x', 'X', 'U':
			base = "16," + hex
		}
		want := strings.Join([]string{accepted, base, specBasePrefix(text)}, "|")
		x, y, z := fmt.GoLeanFmtScannerBase(verb, text, allowed)
		if got := strings.Join([]string{x, y, z}, "|"); got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
