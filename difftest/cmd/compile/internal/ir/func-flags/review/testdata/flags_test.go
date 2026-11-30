package ir

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanReviewIRFlags(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REVIEW_IR_FLAGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	count := 0
	for s.Scan() {
		var flags uint16
		var want string
		if _, err := fmt.Sscan(s.Text(), &flags, &want); err != nil {
			t.Fatal(err)
		}
		n := Func{flags: bitset16(flags)}
		got := []bool{n.Dupok(), n.Wrapper(), n.ABIWrapper(), n.Needctxt(), n.HasDefer(), n.InlinabilityChecked(),
			n.NeverReturns(), n.OpenCodedDeferDisallowed(), n.ClosureResultsLost(), n.IsPackageInit()}
		var wire strings.Builder
		for _, value := range got {
			if value {
				wire.WriteByte('1')
			} else {
				wire.WriteByte('0')
			}
		}
		if wire.String() != want || n.flags != bitset16(flags) {
			t.Fatalf("word %#x gave %s and retained %#x, want %s", flags, wire.String(), n.flags, want)
		}
		count++
	}
	if err := s.Err(); err != nil || count != 13 {
		t.Fatalf("read %d fixtures, error %v", count, err)
	}
}
