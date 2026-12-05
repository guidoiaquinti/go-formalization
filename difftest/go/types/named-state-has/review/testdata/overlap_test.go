package types

import (
	"sync/atomic"
	"testing"
)

func TestGoLeanReviewNamedStateHas(t *testing.T) {
	n := new(Named)
	for _, c := range []struct {
		state uint32
		mask  stateMask
		want  bool
	}{
		{0, 0, false},
		{0, 1, false},
		{1, 0, false},
		{1 << 31, 1, false},
		{1 << 31, 1<<31 | 1, true},
		{1<<31 | 1, 1, true},
		{0xaaaaaaaa, 0x55555555, false},
	} {
		atomic.StoreUint32(&n.state_, c.state)
		if got := n.stateHas(c.mask); got != c.want || atomic.LoadUint32(&n.state_) != c.state {
			t.Fatalf("stateHas(%#x, %#x) = %t, want %t with unchanged stored state", c.state, c.mask, got, c.want)
		}
	}
}
