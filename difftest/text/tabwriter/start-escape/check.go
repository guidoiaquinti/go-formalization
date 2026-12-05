package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const count = 256 * 256
	var input bytes.Buffer
	for previous := range 256 {
		for opener := range 256 {
			fmt.Fprintf(&input, "%d %d\n", previous, opener)
		}
	}
	closers := map[int]int{255: 255, '<': '>', '&': ';'}
	for i, got := range check.LeanRows("godiff-tabwriter-start-escape", count, &input) {
		previous, opener := i/256, i%256
		want, known := closers[opener]
		if !known {
			want = previous
		}
		if got != strconv.Itoa(want) {
			log.Fatalf("previous %d opener %d: Lean returned %q, want %d", previous, opener, got, want)
		}
	}
	const fixture = "difftest/text/tabwriter/start-escape/testdata/start_escape_test.go"
	if err := check.TestInPackage("text/tabwriter", "TestGoLeanStartEscape", fixture); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Go and Lean matched startEscape on all %d byte pairs\n", count)
}
