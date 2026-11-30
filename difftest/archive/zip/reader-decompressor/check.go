package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const methods = 1 << 16
	var input bytes.Buffer
	profiles := [5][3]int{{1, 2, 3}, {1, 2, 3}, {4, 4, 4}, {1, 2, 3}, {1, 2, 3}}
	for profile, registered := range profiles {
		expected := make([]int, methods)
		if profile == 2 {
			for i := range expected {
				expected[i] = 4
			}
		}
		expected[0], expected[8], expected[65535] = registered[0], registered[1], registered[2]
		input.Reset()
		for id := range methods {
			fmt.Fprintln(&input, id, profile)
		}
		for id, got := range check.LeanRows("godiff-zip-reader-decompressor", methods, &input) {
			if want := strconv.Itoa(expected[id]); got != want {
				log.Fatalf("profile %d method %d: Lean got %s, want %s", profile, id, got, want)
			}
		}
	}
	fmt.Printf("%d decompressor lookups agree with Lean\n", len(profiles)*methods)
	if err := check.TestInPackage("archive/zip", "TestGoLeanReaderDecompressor",
		"difftest/archive/zip/reader-decompressor/testdata/decompressor_test.go"); err != nil {
		log.Fatal(err)
	}
}
