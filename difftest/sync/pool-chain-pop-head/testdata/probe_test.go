package sync_test

import (
	"slices"
	"sync"
	"testing"
)

func TestGoLeanPoolChainPopHead(t *testing.T) {
	for length, cases := 0, 1; length <= 4; length, cases = length+1, cases*3 {
		for code := range cases {
			tags := make([]int, length)
			for i, digits := 0, code; i < length; i, digits = i+1, digits/3 {
				tags[i] = digits % 3
				if tags[i] == 2 {
					tags[i] += i
				}
			}
			first := slices.IndexFunc(tags, func(tag int) bool { return tag != 0 })
			var want any
			if first >= 0 && tags[first] != 1 {
				want = tags[first]
			}
			if got, ok, removed := sync.GoLeanPoolChainPopHead(tags); got != want || ok != (first >= 0) || removed != first {
				t.Fatalf("chain %v: got (%v, %t, %d), want (%v, %t, %d)", tags, got, ok, removed, want, first >= 0, first)
			}
			last := length - 1
			for last >= 0 && tags[last] == 0 {
				last--
			}
			want = nil
			if last >= 0 && tags[last] != 1 {
				want = tags[last]
			}
			skipped := max(0, length-1-max(last, 0))
			if got, ok, removed, detached := sync.GoLeanPoolChainPopTail(tags); got != want || ok != (last >= 0) || removed != skipped || !detached {
				t.Fatalf("tail of %v: got (%v, %t, %d, %t), want (%v, %t, %d, true)", tags, got, ok, removed, detached, want, last >= 0, skipped)
			}
		}
	}
}
