package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanBoolToInt(t *testing.T) {
	for want, value := range []bool{false, true} {
		if got := runtime.GoLeanBoolToInt(value); got != want {
			t.Fatalf("bool2int(%t) = %d, want %d", value, got, want)
		}
	}
}
