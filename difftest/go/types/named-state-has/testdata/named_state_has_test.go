package types

import (
	"fmt"
	"go/token"
	"math/rand/v2"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestGoLeanNamedStateHas(t *testing.T) {
	flags := [...]stateMask{lazyLoaded, unpacked, hasMethods, hasUnder, hasVarSize}
	declaredMask := func(subset int) stateMask {
		var mask stateMask
		for i, flag := range flags {
			if subset&(1<<i) != 0 {
				mask |= flag
			}
		}
		return mask
	}
	var rows strings.Builder
	record := func(n *Named, mask stateMask) {
		t.Helper()
		before := atomic.LoadUint32(&n.state_)
		got := n.stateHas(mask)
		if atomic.LoadUint32(&n.state_) != before {
			t.Fatal("stateHas changed stored state")
		}
		fmt.Fprintf(&rows, "%d %d|%t\n", before, mask, got)
	}
	synthetic := NewNamed(NewTypeName(token.NoPos, nil, "Synthetic", nil), Typ[Int], nil)
	for subset := range 1 << len(flags) {
		atomic.StoreUint32(&synthetic.state_, uint32(declaredMask(subset)))
		for mask := range 1 << len(flags) {
			record(synthetic, declaredMask(mask))
		}
	}
	for i := range 32 {
		atomic.StoreUint32(&synthetic.state_, 1<<i)
		for j := range 32 {
			record(synthetic, 1<<j)
		}
	}
	ordinary := NewNamed(NewTypeName(token.NoPos, nil, "Ordinary", nil), nil, nil)
	for mask := range 1 << len(flags) {
		record(ordinary, declaredMask(mask))
	}
	ordinary.SetUnderlying(Typ[Bool])
	for mask := range 1 << len(flags) {
		record(ordinary, declaredMask(mask))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 17_000 {
			state := random.Uint32()
			mask := random.Uint32()
			switch i % 4 {
			case 1:
				mask = ^state
			case 2:
				mask = ^state | 1<<random.IntN(32)
			case 3:
				mask = state & (1 << random.IntN(32))
			}
			atomic.StoreUint32(&synthetic.state_, state)
			record(synthetic, stateMask(mask))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_NAMED_STATE_HAS_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
