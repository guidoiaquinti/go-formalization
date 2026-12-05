package sync_test

import (
	"internal/sync"
	"strconv"
	"testing"
)

func TestGoLeanHashTrieExpand(t *testing.T) {
	for depth := range strconv.IntSize/4 - 1 {
		for oldSlot := range 16 {
			for newSlot := range 16 {
				if !sync.GoLeanHashTrieExpand(depth, oldSlot, newSlot) {
					t.Fatalf("depth=%d old=%d new=%d: unexpected trie expansion", depth, oldSlot, newSlot)
				}
			}
		}
	}
}
