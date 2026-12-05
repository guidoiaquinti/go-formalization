package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFmtReset(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_RESET_CASES"))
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
		if len(fields) != 73 {
			t.Fatalf("case %d: got %d input fields", i, len(fields))
		}
		var old, replacement, flags, width, precision int
		if _, err := fmt.Sscan(input, &old, &replacement, &flags, &width, &precision); err != nil {
			t.Fatal(err)
		}
		var scratch [68]byte
		for j := range scratch {
			b, err := strconv.ParseUint(fields[5+j], 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			scratch[j] = byte(b)
		}
		tail := ",0,0,0," + strings.Join(fields[5:], ",")
		want := fields[0] + tail + "|" + fields[1] + tail
		got, unchanged := fmt.GoLeanFmtReset(old, replacement, flags, width, precision, scratch)
		if got != want || output != want || !unchanged {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s, buffers unchanged %t",
				i, input, got, output, want, unchanged)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
