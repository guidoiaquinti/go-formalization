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

func specUnicodeFormat(value uint64, width, prec, flags int) string {
	digits := strings.ToUpper(strconv.FormatUint(value, 16))
	minimum := 4
	if flags&2 != 0 {
		minimum = max(minimum, prec)
	}
	text := "U+" + strings.Repeat("0", max(0, minimum-len(digits))) + digits
	if flags&16 != 0 && value <= utf8.MaxRune && strconv.IsPrint(rune(value)) {
		text += " '" + string(rune(value)) + "'"
	}
	if flags&1 == 0 {
		return ":" + text
	}
	spaces := strings.Repeat(" ", max(0, width-utf8.RuneCountInString(text)))
	if flags&4 != 0 {
		return ":" + text + spaces
	}
	return ":" + spaces + text
}

func TestGoLeanFmtUnicodeFormat(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_UNICODE_FORMAT_CASES"))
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
		var value uint64
		var width, prec, flags int
		if _, err := fmt.Sscan(input, &value, &width, &prec, &flags); err != nil {
			t.Fatal(err)
		}
		want := specUnicodeFormat(value, width, prec, flags)
		got, zero := fmt.GoLeanFmtUnicode(value, width, prec, flags)
		wantZero := flags&8 != 0
		if got != want || zero != wantZero || output != hex.EncodeToString([]byte(want))+"|"+strconv.FormatBool(wantZero) {
			t.Fatalf("case %d (%s): Go %x|%t, Lean %s, expected %x|%t", i, input, got, zero, output, want, wantZero)
		}
		toggled, _ := fmt.GoLeanFmtUnicode(value, width, prec, flags^8)
		if got != toggled {
			t.Fatalf("case %d (%s): zero flag changed output bytes", i, input)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
