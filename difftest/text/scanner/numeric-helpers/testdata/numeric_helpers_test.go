package scanner

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanScannerNumericHelpers(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SCANNER_NUMERIC_HELPERS_CASES"))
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
		fields := strings.Fields(input)
		word, err := strconv.ParseInt(fields[0], 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		ch := rune(word)
		data := make([]byte, len(fields)-1)
		for j, field := range fields[1:] {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(b)
		}
		got := fmt.Sprintf("%d|%t|%t|%d|%s|%d", lower(ch), isDecimal(ch), isHex(ch),
			digitVal(ch), litname(ch), invalidSep(string(data)))
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
