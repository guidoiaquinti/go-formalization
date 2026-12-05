package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/pool-race-addr/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanPoolRaceAddr",
		dir+"slot_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	const count = 1 << 16
	var input strings.Builder
	for i := range uint64(count) {
		fmt.Fprintln(&input, i)
		fmt.Fprintln(&input, i+1<<32)
	}
	for i, got := range check.LeanRows("godiff-sync-pool-race-addr", 2*count, strings.NewReader(input.String())) {
		word := uint64(i / 2)
		want := fmt.Sprint((word * 0x85ebca6b & 0x7f0000) / 0x10000)
		if got != want {
			log.Fatalf("data word %#x: Lean %s, want slot %s", word+uint64(i%2)<<32, got, want)
		}
	}
	fmt.Printf("%d Go inputs and %d Lean inputs matched the slot specification\n", count+1, 2*count)
}
