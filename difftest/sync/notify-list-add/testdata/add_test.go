package sync_test

import (
	"sync"
	"testing"
)

func TestGoLeanNotifyListAdd(t *testing.T) {
	for low := range uint32(1 << 16) {
		initial := uint32(0xffff0000) | low
		ticket, wait, notified := sync.GoLeanNotifyListAdd(initial)
		if ticket != initial || wait != initial+1 || notified != initial {
			t.Fatalf("initial=%#08x: got ticket=%#08x wait=%#08x notify=%#08x", initial, ticket, wait, notified)
		}
	}
}
