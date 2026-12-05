package sync_test

import (
	"sync"
	"testing"
)

func TestGoLeanIndexLocal(t *testing.T) {
	index, stride := sync.GoLeanIndexLocal()
	if stride != 128 {
		t.Fatalf("poolLocal stride = %d, want 128", stride)
	}
	if index != -1 {
		t.Fatalf("indexLocal returned a different pointer than the array element at index %d", index)
	}
}
