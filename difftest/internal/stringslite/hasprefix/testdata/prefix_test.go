package stringslite_test

import (
	"bufio"
	"fmt"
	"internal/stringslite"
	"os"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

func TestGoLeanAffix(t *testing.T) {
	input, err := os.Open(os.Getenv("GOLEAN_STRINGSLITE_AFFIX_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	scanner := bufio.NewScanner(input)
	for row := 0; scanner.Scan(); row++ {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 {
			t.Fatalf("row %d: incomplete input", row)
		}
		want := fields[0]
		mode := fields[1]
		length, err := strconv.Atoi(fields[2])
		if err != nil || length < 0 || length > len(fields)-3 {
			t.Fatalf("row %d: invalid affix length %q", row, fields[2])
		}
		raw := make([]byte, len(fields)-3)
		for i, field := range fields[3:] {
			value, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			raw[i] = byte(value)
		}
		affix, text := string(raw[:length]), string(raw[length:])
		var got string
		switch mode {
		case "0":
			got = strconv.FormatBool(stringslite.HasPrefix(text, affix))
		case "1":
			got = strconv.FormatBool(stringslite.HasSuffix(text, affix))
		case "2":
			got = fmt.Sprintf("x%x", stringslite.TrimPrefix(text, affix))
		case "3":
			got = fmt.Sprintf("x%x", stringslite.TrimSuffix(text, affix))
		case "4":
			result, matched := stringslite.CutPrefix(text, affix)
			got = fmt.Sprintf("%t:x%x", matched, result)
		case "5":
			result, matched := stringslite.CutSuffix(text, affix)
			got = fmt.Sprintf("%t:x%x", matched, result)
		case "6":
			got = strconv.Itoa(stringslite.Index(text, affix))
		case "7":
			before, after, found := stringslite.Cut(text, affix)
			got = fmt.Sprintf("%t:x%x:x%x", found, before, after)
		case "8":
			got = strconv.Itoa(stringslite.IndexByte(text, affix[0]))
		case "9":
			result := stringslite.Clone(text)
			fresh := unsafe.StringData(result) != unsafe.StringData(text)
			got = fmt.Sprintf("%t:x%x", len(text) > 0 && fresh, result)
		default:
			t.Fatalf("row %d: invalid mode %q", row, mode)
		}
		if got != want {
			t.Fatalf("row %d: mode %s on (%q, %q) = %q, want %q", row, mode, text, affix, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
