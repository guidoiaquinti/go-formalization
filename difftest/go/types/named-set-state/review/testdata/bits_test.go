package types

import (
	"sync/atomic"
	"testing"
)

func TestGoLeanReviewNamedSetState(t *testing.T) {
	n := new(Named)
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, c := range []struct {
		state uint32
		mask  stateMask
		want  uint32
	}{
		{0, 0, 0},
		{1, 0, 1},
		{0, 1 << 31, 1 << 31},
		{1 << 31, 1, 1<<31 | 1},
		{1<<31 | 1, 1, 1<<31 | 1},
		{0xaaaaaaaa, 0x55555555, 0xffffffff},
	} {
		atomic.StoreUint32(&n.state_, c.state)
		n.setState(c.mask)
		if got := atomic.LoadUint32(&n.state_); got != c.want {
			t.Fatalf("setState(%#x, %#x) stored %#x, want %#x", c.state, c.mask, got, c.want)
		}
	}
}
