package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanRawFunctionInfoControl(t *testing.T) {
	expected := [][5]bool{
		{true, true, true, true, true},
		{true, true, false, false, false},
		{true, true, false, false, true},
		{false, false, true, true, true},
		{false, false, true, true, true},
	}
	for i, want := range expected {
		if got := runtime.GoLeanRawFunctionInfoControl(i); got != want {
			t.Errorf("control %d: got %v, want %v", i, got, want)
		}
	}
}
