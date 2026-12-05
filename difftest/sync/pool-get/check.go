package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/pool-get/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanPoolGet",
		dir+"export_test.go", dir+"get_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	for _, private := range []int{0, 1, 2} {
		for _, slow := range []int{0, 3} {
			for _, newValue := range []int{-1, 0, 6} {
				for _, shared := range []string{"", " 4 5"} {
					fmt.Fprintf(&input, "%d %d %d%s\n", private, slow, newValue, shared)
					switch {
					case private != 0:
						expected = append(expected, fmt.Sprintf("%d 0%s", private, shared))
					case shared != "":
						expected = append(expected, "4 0 5")
					case slow != 0:
						expected = append(expected, fmt.Sprintf("%d 0", slow))
					case newValue >= 0:
						expected = append(expected, fmt.Sprintf("%d 1", newValue))
					default:
						expected = append(expected, "0 0")
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-sync-pool-get", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean pool retrieval profiles matched\n", len(expected))
}
