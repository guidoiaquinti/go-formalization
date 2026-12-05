package fmt_test

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanFmtPPState(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_PP_STATE_CASES"))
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
		var w0, p0, wp, precPresent, mask, flag int
		if _, err := fmt.Sscan(input, &w0, &p0, &wp, &precPresent, &mask, &flag); err != nil {
			t.Fatal(err)
		}
		w, hasW, v, hasP, f := fmt.GoLeanPPState(w0, p0, wp != 0, precPresent != 0, mask, flag)
		spec := map[int]int{'-': 1, '+': 6, '#': 24, ' ': 32, '0': 64}
		if w != w0 || hasW != (wp == 1) || v != p0 || hasP != (precPresent == 1) || f != (mask&spec[flag] != 0) {
			t.Fatalf("case %d (%s): Go does not match the state projection", i, input)
		}
		if got := fmt.Sprintf("%d|%t|%d|%t|%t", w, hasW, v, hasP, f); got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
