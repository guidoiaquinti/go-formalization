package sync_test

import (
	"internal/sync"
	"reflect"
	"testing"
	_ "unsafe"
)

// runtime.rand is linked directly by the internal declaration under test.
//
//go:linkname goLeanRuntimeRandOracle runtime.rand
func goLeanRuntimeRandOracle() uint64

func TestGoLeanInternalRuntimeRand(t *testing.T) {
	target := reflect.ValueOf(sync.GoLeanRuntimeRandTarget()).Pointer()
	want := reflect.ValueOf(goLeanRuntimeRandOracle).Pointer()
	if target != want {
		t.Fatalf("internal runtime_rand code pointer = %#x, runtime.rand = %#x", target, want)
	}

	// Exercise the exact declaration without assuming a seeded sequence.
	var someOne uint64
	allOne := ^uint64(0)
	for range 60007 {
		word := sync.GoLeanRuntimeRand()
		someOne |= word
		allOne &= word
	}
	if someOne != ^uint64(0) || allOne != 0 {
		t.Fatalf("live draws did not vary in every bit: OR=%#x AND=%#x", someOne, allOne)
	}
}
