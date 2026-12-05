package fmt_test

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanFmtTextPadding(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_TEXT_PADDING_CASES"))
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
		fields := strings.SplitN(input, " ", 6)
		var width, prec, flags, capacity, n int
		if _, err := fmt.Sscan(input, &width, &prec, &flags, &capacity, &n); err != nil {
			t.Fatal(err)
		}
		data, err := hex.DecodeString(fields[5])
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.GoLeanFmtTextPadding(string(data), width, prec, flags, capacity, n); got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
