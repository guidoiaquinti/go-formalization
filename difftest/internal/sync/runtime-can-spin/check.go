package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/internal/sync/runtime-can-spin/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanRuntimeCanSpin", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	for _, iteration := range []int{-1, 0, 3, 4, 5} {
		for cpus := 1; cpus <= 4; cpus++ {
			for ps := 1; ps <= cpus; ps++ {
				for idle := 0; idle < ps; idle++ {
					for spinning := 0; spinning+idle < ps; spinning++ {
						for empty := range 2 {
							fmt.Fprintln(&input, iteration, cpus, ps, idle, spinning, empty)
							otherActive := ps - 1 - idle - spinning
							expected = append(expected, strconv.FormatBool(iteration <= 3 && cpus > 1 && otherActive > 0 && empty == 1))
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-internal-sync-runtime-can-spin", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Go scheduler profiles and %d Lean spin predicates matched\n", len(expected))
}
