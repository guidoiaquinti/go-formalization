package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanHistogramNilBuckets(t *testing.T) {
	for _, reused := range []bool{false, true} {
		if !runtime.GoLeanHistogramNilBuckets(reused) {
			t.Fatalf("reuse %t: nil-bucket panic did not preserve the expected published state", reused)
		}
	}
}
