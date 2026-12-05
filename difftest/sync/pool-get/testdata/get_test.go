package sync_test

import (
	"runtime"
	"slices"
	"sync"
	"testing"
)

func TestGoLeanPoolGet(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	var typedNil *int
	for _, private := range []any{nil, typedNil, 2} {
		for _, slow := range []any{nil, 3} {
			for _, newValue := range []int{-1, 0, 6} {
				for _, shared := range [][]int{nil, {4, 5}} {
					var want any
					wantRest, wantCalls := shared, 0
					switch {
					case private != nil:
						want = private
					case len(shared) > 0:
						want, wantRest = shared[0], shared[1:]
					case slow != nil:
						want = slow
					case newValue >= 0:
						wantCalls = 1
						if newValue != 0 {
							want = newValue
						}
					}
					got, after, rest, calls := sync.GoLeanPoolGet(private, slow, shared, newValue)
					if got != want || after != nil || !slices.Equal(rest, wantRest) || calls != wantCalls {
						t.Fatalf("private=%#v slow=%#v New=%d shared=%v: got (%#v, %#v, %v, %d), want (%#v, nil, %v, %d)",
							private, slow, newValue, shared, got, after, rest, calls, want, wantRest, wantCalls)
					}
				}
			}
		}
	}
}
