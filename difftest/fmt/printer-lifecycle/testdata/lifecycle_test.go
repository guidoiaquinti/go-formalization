package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func specPrinterLifecycle(flags, length, capacity, errors, errorCapacity int) string {
	state := func(length, capacity int, nilBuf bool, errors, errorCapacity int, nilErrors bool) string {
		return fmt.Sprintf("%t,%t,false,false,false,1,0,0,0,%d,%d,%t,%d,%d,%t",
			flags&1 != 0, flags&2 != 0, length, capacity, nilBuf, errors, errorCapacity, nilErrors)
	}
	nilBuf, nilErrors := flags&32 != 0, flags&64 != 0
	before := state(length, capacity, nilBuf, errors, errorCapacity, nilErrors)
	if capacity > 65536 {
		capacity, nilBuf = 0, true
	}
	if errorCapacity > 8 {
		errorCapacity, nilErrors = 0, true
	}
	return before + "|" + state(0, capacity, nilBuf, 0, errorCapacity, nilErrors)
}

func TestGoLeanFmtPrinterLifecycle(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_PRINTER_LIFECYCLE_CASES"))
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
		var flags, length, capacity, errors, errorCapacity int
		if _, err := fmt.Sscan(input, &flags, &length, &capacity, &errors, &errorCapacity); err != nil {
			t.Fatal(err)
		}
		want := specPrinterLifecycle(flags, length, capacity, errors, errorCapacity)
		got, intact := fmt.GoLeanFmtPrinterLifecycle(flags, length, capacity, errors, errorCapacity)
		if !intact || got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s, scratch intact %t", i, input, got, output, want, intact)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
