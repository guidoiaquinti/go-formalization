package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanPrintBool(t *testing.T) {
	for _, test := range []struct {
		value bool
		want  string
	}{
		{false, "false"},
		{true, "true"},
	} {
		if got := runtime.CaptureGoLeanPrintBool(test.value); got != test.want {
			t.Errorf("printbool(%t) emitted %q, want %q", test.value, got, test.want)
		}
	}
}
