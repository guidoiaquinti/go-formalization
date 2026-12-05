package sync_test

import (
	"math"
	"sync"
	"testing"
)

func TestGoLeanNotifyListNotifyOne(t *testing.T) {
	for _, start := range []uint32{0, math.MaxUint32} {
		for pending := range uint32(17) {
			want := start
			if pending != 0 {
				want++
			}
			wait, notified := sync.GoLeanNotifyListNotifyOne(start, pending, false)
			if wait != start+pending || notified != want {
				t.Fatalf("start=%d pending=%d: got (%d, %d), want (%d, %d)",
					start, pending, wait, notified, start+pending, want)
			}
			wait, notified = sync.GoLeanNotifyListNotifyOne(start, pending, true)
			if want := start + pending; wait != want || notified != want {
				t.Fatalf("notify-all start=%d pending=%d: got (%d, %d), want (%d, %d)",
					start, pending, wait, notified, want, want)
			}
		}
	}
}
