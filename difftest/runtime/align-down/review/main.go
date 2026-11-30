package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	cases := []struct{ N, A, Want uint64 }{
		{15, 4, 12},
		{15, 6, 10},
		{7, 0, 0},
		{0, 64, 0},
	}
	for _, width := range []int{32, 64} {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprintln(&input, width, c.N, c.A)
		}
		floorFailures, maskFailures := 0, 0
		for i, row := range check.LeanRows("godiff-runtime-align-down", len(cases), &input) {
			c := cases[i]
			if row != strconv.FormatUint(c.Want, 10) {
				log.Fatalf("width %d case %d: got %s, want %d", width, i, row, c.Want)
			}
			floor := c.N
			if c.A != 0 {
				floor = c.N / c.A * c.A
			}
			if floor != c.Want {
				floorFailures++
			}
			if c.N&^c.A != c.Want {
				maskFailures++
			}
		}
		if floorFailures != 2 || maskFailures != 3 {
			log.Fatalf("width %d: floor mutant failed %d cases and unadjusted-mask mutant failed %d", width, floorFailures, maskFailures)
		}
	}
	file, err := os.CreateTemp("", "golean-align-down-review-*.json")
	must(err)
	defer os.Remove(file.Name())
	enc := json.NewEncoder(file)
	for _, c := range cases {
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_ALIGN_DOWN", file.Name()))
	const fixture = "difftest/runtime/align-down/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanAlignDown", fixture+"export_test.go", fixture+"align_down_test.go"))
	fmt.Println("Four native and Lean fixtures passed; floor and unadjusted-mask mutants failed two and three cases per width.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
