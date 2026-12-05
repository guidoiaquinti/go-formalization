package sync_test

import (
	"internal/sync"
	"testing"
)

func TestGoLeanHashTrieFind(t *testing.T) {
	for key := range 5 {
		for mode := range 3 {
			if !sync.GoLeanHashTrieFind(key, mode) {
				t.Fatalf("key=%d mode=%d: unexpected find tuple", key, mode)
			}
		}
	}
}
