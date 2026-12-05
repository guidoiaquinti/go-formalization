package sync_test

import (
	"sync"
	"testing"
)

func TestGoLeanPoolRaceAddr(t *testing.T) {
	if matches, addr := sync.GoLeanPoolRaceAddr(); !matches {
		t.Fatalf("unexpected hash slot for data word %#x", addr)
	}
}
