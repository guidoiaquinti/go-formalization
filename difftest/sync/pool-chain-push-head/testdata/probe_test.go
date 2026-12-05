package sync_test

import (
	"sync"
	"testing"
)

func TestGoLeanPoolChainPushHead(t *testing.T) {
	for count := 0; count <= 64; count++ {
		size := 8
		for remaining := count; remaining >= size; {
			remaining -= size
			size *= 2
		}
		route := "reuse"
		switch count {
		case 0:
			route = "init"
		case 8, 24, 56:
			route = "grow"
		}
		for _, value := range []any{nil, 900} {
			mode, capacity, linksOK, valueOK := sync.GoLeanPoolChainPushHead(count, value)
			if mode != route || capacity != size || !linksOK || !valueOK {
				t.Fatalf("count=%d payload=%v: got (%s, %d, links=%t, value=%t), want (%s, %d, true, true)",
					count, value, mode, capacity, linksOK, valueOK, route, size)
			}
		}
	}
}
