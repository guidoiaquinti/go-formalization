package sync_test

import (
	"internal/sync"
	"testing"
)

func TestGoLeanHashTrieLoad(t *testing.T) {
	for _, populated := range []bool{false, true} {
		for query := range 6 {
			wantFound := populated && query < 3
			wantValue := 0
			if wantFound {
				wantValue = query * 21
			}
			value, found, initialized := sync.GoLeanHashTrieLoad(populated, query)
			if value != wantValue || found != wantFound || !initialized {
				t.Fatalf("populated=%t query=%d: got (%d, %t), initialized=%t; want (%d, %t)",
					populated, query, value, found, initialized, wantValue, wantFound)
			}
			if value, found := sync.GoLeanHashTrieEntryLookup(populated, query); value != wantValue || found != wantFound {
				t.Fatalf("entry lookup populated=%t query=%d: got (%d, %t), want (%d, %t)",
					populated, query, value, found, wantValue, wantFound)
			}
			for mode := range 3 {
				wantCalls := 0
				if wantFound && mode != 0 {
					wantCalls = 1
				}
				want, matched := wantValue, wantFound
				if mode == 2 {
					want, matched = 0, false
				}
				value, found, calls := sync.GoLeanHashTrieEntryLookupWithValue(populated, query, mode)
				if value != want || found != matched || calls != wantCalls {
					t.Fatalf("populated=%t query=%d mode=%d: got (%d, %t, %d), want (%d, %t, %d)",
						populated, query, mode, value, found, calls, want, matched, wantCalls)
				}
			}
		}
	}
}
