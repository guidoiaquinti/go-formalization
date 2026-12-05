package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func specGetField(index int, addressable bool, value int) string {
	switch index {
	case 0:
		return fmt.Sprintf("int,false,%d,%t,true", value, addressable)
	case 1:
		return fmt.Sprintf("int,false,%d,%t,false", value, addressable)
	case 2:
		return fmt.Sprintf("interface,true,0,%t,true", addressable)
	case 3:
		return fmt.Sprintf("int,false,%d,false,true", value)
	case 4:
		return fmt.Sprintf("int,false,%d,false,false", value)
	case 5:
		return "ptr,true,0,false,true"
	case 6:
		return fmt.Sprintf("ptr,false,%d,%t,true", value, addressable)
	case 7:
		return fmt.Sprintf("ptr,false,%d,false,false", value)
	default:
		return "panic"
	}
}

func TestGoLeanFmtGetField(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_GET_FIELD_CASES"))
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
		var index, addressable, n int
		if _, err := fmt.Sscan(input, &index, &addressable, &n); err != nil {
			t.Fatal(err)
		}
		want := specGetField(index, addressable != 0, n)
		if got := fmt.GoLeanFmtGetField(index, addressable != 0, n); got != want || output != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s, expected %s", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
