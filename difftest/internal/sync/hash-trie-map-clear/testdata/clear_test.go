package sync_test

import (
	"internal/sync"
	"testing"
)

func TestGoLeanHashTrieClear(t *testing.T) {
	if !sync.GoLeanHashTrieClear(false, 0) {
		t.Fatal("clear on zero-value map failed")
	}
	for subset := range 32 {
		if !sync.GoLeanHashTrieClear(true, subset) {
			t.Fatalf("clear failed for initialized subset %05b", subset)
		}
	}
}
