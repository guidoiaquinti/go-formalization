package unicode_test

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

func TestGoLeanRangeHelpers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_UNICODE_RANGE_HELPERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for row := 0; scanner.Scan(); row++ {
		fields := strings.Fields(scanner.Text())
		values := make([]int64, len(fields)-1)
		for i, field := range fields[1:] {
			values[i], err = strconv.ParseInt(field, 10, 64)
			if err != nil {
				t.Fatal(err)
			}
		}
		got := unicode.GoLeanRangeHelper(values)
		if got != fields[0] {
			t.Fatalf("row %d: Go=%q, want %q", row, got, fields[0])
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
