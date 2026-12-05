package types

import (
	"go/token"
	"testing"
)

func TestGoLeanReviewNamedResolveUnderlying(t *testing.T) {
	pkg := NewPackage("review", "review")
	check := NewChecker(&Config{}, token.NewFileSet(), pkg, nil)
	for _, cached := range []int{-1, 0, 1} {
		var nodes [3]*Named
		var rhs Type = Typ[Bool]
		for i := len(nodes) - 1; i >= 0; i-- {
			alias := NewAlias(NewTypeName(token.NoPos, pkg, "Alias", nil), rhs)
			n := check.newNamed(NewTypeName(token.NoPos, pkg, "Node", nil), alias, nil)
			n.unpack()
			nodes[i], rhs = n, n
		}
		if cached >= 0 {
			n := nodes[cached]
			n.mu.Lock()
			n.underlying = Typ[String]
			n.setState(hasUnder)
			n.mu.Unlock()
		}
		for range 2 {
			nodes[0].resolveUnderlying()
			for i, n := range nodes {
				var want Type = Typ[Bool]
				if cached >= 0 {
					want = nil
					if i <= cached {
						want = Typ[String]
					}
				}
				if n.underlying != want || n.stateHas(hasUnder) != (want != nil) || n.check != check {
					t.Fatalf("cached %d, node %d: underlying=%v hasUnder=%t, want %v",
						cached, i, n.underlying, n.stateHas(hasUnder), want)
				}
			}
		}
	}
}
