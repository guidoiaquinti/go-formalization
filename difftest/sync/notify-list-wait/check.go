package main

import (
	"bytes"
	"fmt"
	"log"
	"math"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	count := 0
	for _, start := range []uint32{0, math.MaxUint32} {
		for size := uint32(1); size <= 16; size++ {
			for ticket := range size {
				fmt.Fprintln(&wire, start+ticket, start+size)
				count++
			}
		}
	}
	const dir = "difftest/sync/notify-list-wait/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanNotifyListWait",
		dir+"export_test.go", dir+"wait_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-sync-notify-list-wait", count, &wire) {
		if got != "true" {
			log.Fatalf("profile %d: Lean returned %q for an already-notified ticket", i, got)
		}
	}
	fmt.Printf("%d Go and Lean already-notified ticket cases matched\n", count)
}
