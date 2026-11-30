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

type fixture struct {
	N, A uint64
	Want string
}

func fixtures(max uint64) []fixture {
	return []fixture{
		{0, 0, "divide-by-zero"},
		{max, 0, "divide-by-zero"},
		{0, 3, "0"},
		{7, 3, "3"},
		{9, 3, "3"},
		{max - 3, 4, strconv.FormatUint(max/4, 10)},
		{max - 2, 4, "0"},
		{max, 2, "0"},
	}
}

func main() {
	for _, width := range []int{32, 64} {
		cases := fixtures(^uint64(0) >> (64 - width))
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprintln(&input, width, c.N, c.A)
		}
		var floorFailures, ceilFailures, zeroFailures int
		for i, got := range check.LeanRows("godiff-runtime-div-round-up", len(cases), &input) {
			c := cases[i]
			if got != c.Want {
				log.Fatalf("width %d, (%d, %d): Lean = %q, want %q", width, c.N, c.A, got, c.Want)
			}
			if c.A == 0 {
				if got != "0" {
					zeroFailures++
				}
				continue
			}
			floor := c.N / c.A
			ceil := floor
			if c.N%c.A != 0 {
				ceil++
			}
			if strconv.FormatUint(floor, 10) != got {
				floorFailures++
			}
			if strconv.FormatUint(ceil, 10) != got {
				ceilFailures++
			}
		}
		if floorFailures != 3 || ceilFailures != 2 || zeroFailures != 2 {
			log.Fatalf("width %d: floor, overflow-free ceil and zero-divisor mutants failed %d, %d and %d", width, floorFailures, ceilFailures, zeroFailures)
		}
	}
	compareNative()
	fmt.Println("Eight fixtures per Lean width and eight native fixtures passed. Floor, overflow-free ceil and zero-divisor mutants failed 3, 2 and 2 cases at each width.")
}

func compareNative() {
	file, err := os.CreateTemp("", "golean-runtime-div-review-*.json")
	must(err)
	defer os.Remove(file.Name())
	encoder := json.NewEncoder(file)
	for _, c := range fixtures(uint64(^uintptr(0))) {
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_DIV_ROUND_UP", file.Name()))
	const data = "difftest/runtime/div-round-up/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanDivRoundUp",
		data+"export_test.go", data+"div_round_up_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
