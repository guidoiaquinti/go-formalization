package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func specScannerLifecycle(flags, limit, width, length, capacity int) string {
	reader := 2
	if flags&4 != 0 {
		reader = 1
	}
	state := func(valid, space, newline bool, arg, limit, width, reader, length int) string {
		return fmt.Sprintf("%t,%t,%t,%d,%d,%d,0,false,%d,%d,%d",
			valid, space, newline, arg, limit, width, reader, length, capacity)
	}
	const huge = 1 << 30
	before := state(true, flags&1 != 0, flags&2 != 0, huge, huge, huge, reader, length)
	after := before
	if flags&8 != 0 {
		after = state(true, flags&16 != 0, flags&32 != 0, limit-1, limit, width, reader, length)
	} else if capacity <= 1024 {
		after = state(true, flags&1 != 0, flags&2 != 0, huge, huge, huge, 0, 0)
	}
	return before + "|" + after
}

func TestGoLeanFmtScannerLifecycle(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCANNER_LIFECYCLE_CASES"))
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
		var flags, count, limit, width, length, capacity int
		if _, err := fmt.Sscan(input, &flags, &count, &limit, &width, &length, &capacity); err != nil {
			t.Fatal(err)
		}
		want := specScannerLifecycle(flags, limit, width, length, capacity)
		got, intact := fmt.GoLeanFmtScannerLifecycle(flags, count, limit, width, length, capacity)
		if !intact || got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s, storage intact %t", i, input, got, output, want, intact)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
