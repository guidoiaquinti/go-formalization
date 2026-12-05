package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"
	"sync"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type trapLocker struct{}

func (*trapLocker) Lock()   { panic("NewCond called Lock") }
func (*trapLocker) Unlock() { panic("NewCond called Unlock") }

func main() {
	var wire bytes.Buffer
	lockers := []sync.Locker{nil, (*trapLocker)(nil), &trapLocker{}, new(sync.Mutex), new(sync.RWMutex).RLocker()}
	for id, locker := range lockers {
		first, second := sync.NewCond(locker), sync.NewCond(locker)
		if first == nil || second == nil || first == second || first.L != locker || second.L != locker {
			log.Fatalf("locker profile %d (%T): expected distinct Cond values retaining the supplied locker", id, locker)
		}
		fmt.Fprintln(&wire, id)
	}
	for id, got := range check.LeanRows("godiff-sync-new-cond", len(lockers), &wire) {
		if got != strconv.Itoa(id) {
			log.Fatalf("locker profile %d: Lean returned identity %q", id, got)
		}
	}
	fmt.Printf("%d Go and Lean NewCond locker profiles matched\n", len(lockers))
}
