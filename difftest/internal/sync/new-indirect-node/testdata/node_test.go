package sync_test

import (
	"internal/sync"
	"testing"
)

func TestGoLeanNewIndirectNode(t *testing.T) {
	for _, hasParent := range []bool{false, true} {
		if !sync.GoLeanNewIndirectNode(hasParent) {
			t.Fatalf("parent present=%t: unexpected node identity or initial fields", hasParent)
		}
	}
	for key, value := range [][]int{nil, {42}} {
		if !sync.GoLeanNewEntryNode(key, value) {
			t.Fatalf("key %d: unexpected entry identity or initial fields", key)
		}
	}
}
