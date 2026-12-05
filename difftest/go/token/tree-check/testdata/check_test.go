package token

import (
	"fmt"
	"testing"
)

func TestGoLeanTreeCheck(t *testing.T) {
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("disabled node.check panicked: %v", p)
		}
	}()
	for l := -1; l <= 3; l++ {
		for r := -1; r <= 3; r++ {
			child := func(h int) *node {
				if h < 0 {
					return nil
				}
				return &node{height: int32(h)}
			}
			var receiver *node
			if l >= 0 {
				receiver = &node{left: child(l), right: child(r), height: -99, balance: 99}
			}
			parent := child(r)
			receiver.check(parent)
			for h := -1; h <= 5; h++ {
				for b := -5; b <= 5; b++ {
					n := &node{left: child(l), right: child(r), height: int32(h), balance: int32(b)}
					got := observeNodeBalance(n)
					want := "ok"
					switch {
					case b != r-l:
						want = "bad node.balance"
					case b < -2 || b > 2:
						want = fmt.Sprintf("node.balance out of range: %d", b)
					case h != 1+max(l, r):
						want = "bad node.height"
					}
					if got != want {
						t.Fatalf("(%d,%d,%d,%d): got %q want %q", l, r, h, b, got, want)
					}
				}
			}
		}
	}
}

func observeNodeBalance(n *node) (outcome string) {
	defer func() {
		if p := recover(); p != nil {
			outcome = fmt.Sprint(p)
		}
	}()
	n.checkBalance()
	return "ok"
}
