package sync_test

import (
	"internal/sync"
	"testing"
)

func TestGoLeanIndirectEmpty(t *testing.T) {
	for mask := range 1 << 16 {
		if got, want := sync.GoLeanIndirectEmpty(uint16(mask)), mask == 0; got != want {
			t.Fatalf("mask %#04x: empty = %t, want %t", mask, got, want)
		}
	}
}
