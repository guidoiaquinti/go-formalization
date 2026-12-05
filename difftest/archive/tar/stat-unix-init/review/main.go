package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/archive/tar/stat-unix-init/review/testdata/review_test.go"
	if err := check.TestInPackage("archive/tar", "TestGoLeanReviewUnixStatHook", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("53 105 106 0 0 0 0 0 0\n53\n")
	want := []string{"statUnix 105 106 0 0 0 0 53", "statUnix 0 0 -62135596800 0 -62135596800 0 53"}
	for i, got := range check.LeanRows("godiff-tar-stat-unix-init", len(want), input) {
		if got != want[i] {
			log.Fatalf("Unix stat hook control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent Unix stat hook controls")
}
