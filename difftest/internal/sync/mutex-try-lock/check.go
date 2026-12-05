package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var wire bytes.Buffer
	var states []uint32
	record := func(state uint32) {
		states = append(states, state)
		fmt.Fprintln(&wire, state)
	}
	for _, waiters := range []uint32{0, 1, 2, 1 << 28, (1 << 29) - 1} {
		for flags := range uint32(8) {
			record(waiters<<3 | flags)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			record(random.Uint32())
		}
	}
	for i, got := range check.LeanRows("godiff-internal-sync-mutex-try-lock", len(states), &wire) {
		state := states[i]
		acquired := state&5 == 0
		next := state
		if acquired {
			next |= 1
		}
		if want := fmt.Sprintf("%t %d", acquired, next); got != want {
			return fmt.Errorf("state %#08x: Lean %q, want %q", state, got, want)
		}
	}
	file, err := os.CreateTemp("", "golean-mutex-state-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := gob.NewEncoder(file).Encode(states)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_MUTEX_STATE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/internal/sync/mutex-try-lock/testdata/try_lock_test.go"
	if err := check.TestInPackage("internal/sync", "TestGoLeanInternalTryLock", "difftest/internal/sync/mutex-try-lock/testdata/export_test.go", fixture); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean internal mutex state cases matched\n", len(states))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
