package fmt_test

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanFmtArgumentParsing(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_ARGUMENT_PARSING_CASES"))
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
		fields := strings.SplitN(input, " ", 9)
		var start, stop, arg, index, count, flags, kind int
		var number int64
		if _, err := fmt.Sscan(input, &start, &stop, &arg, &index, &count, &flags, &kind, &number); err != nil {
			t.Fatal(err)
		}
		data, err := hex.DecodeString(fields[8])
		if err != nil {
			t.Fatal(err)
		}
		got := fmt.GoLeanFmtArgumentParsing(string(data), start, stop, arg, index, count, flags, kind, number)
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
