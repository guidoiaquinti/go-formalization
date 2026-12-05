package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const steps = 8
	var wire bytes.Buffer
	var expected []string
	for profile := range 1 << steps {
		var mutex sync.Mutex
		var results strings.Builder
		results.WriteString("results")
		held := false
		for step := range steps {
			if step > 0 {
				wire.WriteByte(' ')
			}
			if profile&(1<<step) == 0 {
				wire.WriteByte('0')
				if held {
					mutex.Unlock()
					held = false
				}
				continue
			}
			wire.WriteByte('1')
			want := !held
			if got := mutex.TryLock(); got != want {
				log.Fatalf("profile %08b step %d: TryLock = %t, want %t", profile, step, got, want)
			}
			results.WriteByte(' ')
			results.WriteString(strconv.FormatBool(want))
			held = true
		}
		if held {
			mutex.Unlock()
		}
		wire.WriteByte('\n')
		expected = append(expected, results.String())
	}
	for i, got := range check.LeanRows("godiff-sync-mutex-try-lock", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %08b: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean sequential TryLock profiles matched\n", len(expected))
}
