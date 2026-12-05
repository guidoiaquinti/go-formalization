package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestGoLeanFmtPrintValue(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_PRINT_VALUE_CASES"))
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
		var kind, n, flags int
		var verb rune
		if _, err := fmt.Sscan(input, &kind, &n, &verb, &flags); err != nil {
			t.Fatal(err)
		}
		got, arg := fmt.GoLeanFmtPrintValue(kind, n, verb, flags)
		format := ":%"
		if flags&1 != 0 {
			format += "+"
		}
		if flags&2 != 0 {
			format += "#"
		}
		want := fmt.Sprintf(format+string(verb), arg)
		if kind == 0 {
			want = fmt.Sprintf(format+string(verb), reflect.Value{})
		} else if kind == 7 && flags&2 != 0 {
			want = ":interface {}(nil)"
		}
		if got != want || output != fmt.Sprintf("%x", want) {
			t.Fatalf("case %d (%s): Go %q, Lean %s, expected %q", i, input, got, output, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
