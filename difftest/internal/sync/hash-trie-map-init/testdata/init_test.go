package sync_test

import (
	"internal/sync"
	"testing"
)

func TestGoLeanHashTrieInit(t *testing.T) {
	for profile := range 3 {
		for _, slow := range []bool{false, true} {
			if !sync.GoLeanHashTrieInit(profile, slow) {
				t.Fatalf("profile %d, slow=%t: unexpected map state or held initialization lock", profile, slow)
			}
		}
	}
}
