package sync_test

import (
	"runtime"
	"sync"
	"testing"
)

func TestGoLeanPoolPin(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	if raised := sync.GoLeanPoolPinNil(); raised != "nil Pool" {
		t.Fatalf("nil pin raised %v, want nil Pool", raised)
	}
	if same, pid := sync.GoLeanPoolPinCached(); !same || pid != 0 {
		t.Fatalf("cached pin returned original local=%t and P=%d", same, pid)
	}
	if same, size, pid := sync.GoLeanPoolPinCold(); !same || size != 1 || pid != 0 {
		t.Fatalf("cold pin returned installed local=%t, size=%d and P=%d", same, size, pid)
	}
}
