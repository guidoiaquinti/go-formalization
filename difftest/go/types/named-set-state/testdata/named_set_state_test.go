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

func TestGoLeanNamedSetState(t *testing.T) {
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
		n.mu.Lock()
		defer n.mu.Unlock()
		before := atomic.LoadUint32(&n.state_)
		object, underlying := n.obj, n.underlying
		n.setState(mask)
		if n.obj != object || n.underlying != underlying {
			t.Fatal("setState changed unrelated Named fields")
		}
		fmt.Fprintf(&rows, "%d %d|%d\n", before, mask, atomic.LoadUint32(&n.state_))
	}
	synthetic := NewNamed(NewTypeName(token.NoPos, nil, "Synthetic", nil), Typ[Int], nil)
	for subset := range 1 << len(flags) {
		for mask := range 1 << len(flags) {
			atomic.StoreUint32(&synthetic.state_, uint32(declaredMask(subset)))
			record(synthetic, declaredMask(mask))
		}
	}
	for i := range 32 {
		for j := range 32 {
			atomic.StoreUint32(&synthetic.state_, 1<<i)
			record(synthetic, 1<<j)
		}
	}
	ordinary := NewNamed(NewTypeName(token.NoPos, nil, "Ordinary", nil), nil, nil)
	record(ordinary, 0)
	ordinary.SetUnderlying(Typ[Bool])
	record(ordinary, 0)
	record(ordinary, hasUnder)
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
	if err := os.WriteFile(os.Getenv("GOLEAN_NAMED_SET_STATE_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
