package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanPrintBoolReview(t *testing.T) {
	constantFailures, newlineFailures := 0, 0
	for _, c := range []struct {
		input bool
		want  string
	}{{true, "true"}, {false, "false"}, {true, "true"}} {
		got := runtime.CaptureGoLeanPrintBool(c.input)
		if got != c.want {
			t.Fatalf("printbool(%t) = %q, want %q", c.input, got, c.want)
		}
		if "false" != c.want {
			constantFailures++
		}
		if got+"\n" != c.want {
			newlineFailures++
		}
	}
	if constantFailures != 2 || newlineFailures != 3 {
		t.Fatalf("unexpected failure counts: constant=%d newline=%d", constantFailures, newlineFailures)
	}
	t.Log("Three Boolean output controls passed. Constant false failed twice, and adding a newline failed all three.")
}
