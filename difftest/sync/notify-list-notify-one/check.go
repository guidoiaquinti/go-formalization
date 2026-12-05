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
	var expected []string
	for _, start := range []uint32{0, math.MaxUint32} {
		for pending := range uint32(17) {
			fmt.Fprintln(&wire, start+pending, start)
			want := start
			if pending != 0 {
				want++
			}
			expected = append(expected, fmt.Sprintf("%d %d", want, start+pending))
		}
	}
	const dir = "difftest/sync/notify-list-notify-one/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanNotifyListNotifyOne",
		dir+"export_test.go", dir+"notify_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-sync-notify-list-notify-one", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean profiles matched per notify method\n", len(expected))
}
