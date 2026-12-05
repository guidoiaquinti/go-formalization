package sync_test

import (
	"runtime"
	"slices"
	"sync"
	"testing"
)

func TestGoLeanPoolPut(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	var typedNil *int
	for _, value := range []any{nil, typedNil, 2} {
		for _, private := range []any{nil, 3} {
			for _, shared := range [][]any{nil, {4, 5}} {
				wantPrivate, wantShared := private, shared
				switch {
				case value == nil:
				case private == nil:
					wantPrivate = value
				default:
					wantShared = append([]any{value}, shared...)
				}
				gotPrivate, gotShared := sync.GoLeanPoolPut(value, private, shared)
				if gotPrivate != wantPrivate || !slices.Equal(gotShared, wantShared) {
					t.Fatalf("put(%#v), private=%#v shared=%#v: got (%#v, %#v), want (%#v, %#v)",
						value, private, shared, gotPrivate, gotShared, wantPrivate, wantShared)
				}
			}
		}
	}
	var nilPool *sync.Pool
	nilPool.Put(nil)
}
