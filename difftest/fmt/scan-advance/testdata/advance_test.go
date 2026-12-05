package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFmtScanAdvance(t *testing.T) {
	for _, witness := range []struct{ format, input, want string }{
		{"", "abc", "0,0,616263,false"},
		{"%d", "abc", "0,0,616263,false"},
		{"%%", "%a", "2,1,61,false"},
		{"界", "界x", "3,1,78,false"},
		{"x", "界", "-1,0,e7958c,false"},
		{"\n", " x", "err:newline in format does not match input,2,,false"},
	} {
		if got := fmt.GoLeanFmtScanAdvance(witness.format, witness.input, 20); got != witness.want {
			t.Fatalf("format %q, input %q: Go %s, expected %s", witness.format, witness.input, got, witness.want)
		}
	}
	file, err := os.Open(os.Getenv("GOLEAN_FMT_SCAN_ADVANCE_CASES"))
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
		var limit, length int
		if _, err := fmt.Sscan(input, &limit, &length); err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(input)[2:]
		data := make([]byte, len(fields))
		for j, field := range fields {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[j] = byte(b)
		}
		if got := fmt.GoLeanFmtScanAdvance(string(data[:length]), string(data[length:]), limit); got != output {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, output)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
