package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func specScanCharacter(text string, width, limit int) string {
	switch {
	case limit == 0:
		return fmt.Sprintf("1,0,,0,false,%x", text)
	case text == "":
		return "1,0,,0,true,"
	}
	r, n := utf8.DecodeRuneInString(text)
	if uint64(r) >= uint64(1)<<(width-1) {
		return fmt.Sprintf("2,0,%x,1,false,%x", "overflow on character value "+string(r), text[n:])
	}
	return fmt.Sprintf("0,%d,,1,false,%x", r, text[n:])
}

func TestGoLeanFmtScanCharacter(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCAN_CHARACTER_CASES"))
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
		var width, limit int
		if _, err := fmt.Sscan(input, &width, &limit); err != nil {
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
		text := string(data)
		want := specScanCharacter(text, width, limit)
		if got := fmt.GoLeanFmtScanCharacter(text, width, limit); got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
