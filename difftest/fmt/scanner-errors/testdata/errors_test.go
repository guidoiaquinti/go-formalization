package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFmtScannerErrors(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCANNER_ERRORS_CASES"))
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
		var previous, mode int
		if _, err := fmt.Sscan(input, &previous, &mode); err != nil {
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
		expected := []int{previous, 1, 2, 3, previous, previous, 0, 3}[mode]
		var message string
		switch expected {
		case 1, 2:
			message = string(data)
		case 3:
			message = "EOF"
		}
		want := fmt.Sprintf("%d,%x,%t", expected, message, mode == 4 || mode == 5)
		identity, text, escaped := fmt.GoLeanFmtScannerErrors(previous, mode, string(data))
		got := fmt.Sprintf("%d,%x,%t", identity, text, escaped)
		if got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, want %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
