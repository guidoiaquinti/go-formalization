package sync_test

import (
	"internal/sync"
	"reflect"
	"runtime"
	"testing"
)

func TestGoLeanInternalRuntimeDoSpin(t *testing.T) {
	spin := sync.GoLeanRuntimeDoSpin()
	target := runtime.FuncForPC(reflect.ValueOf(spin).Pointer())
	if target == nil || target.Name() != "internal/sync.runtime_doSpin" {
		t.Fatalf("unexpected spin adapter target: %v", target)
	}
	for range 64 {
		spin()
	}
}
