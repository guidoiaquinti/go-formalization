package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	total := 0
	for start := 0; start < 1<<16; start += 2048 {
		var input bytes.Buffer
		var want []string
		for method := start; method < start+2048; method++ {
			profiles := []int{0, 1, 2}
			if method == 0 || method == 8 {
				profiles = []int{3}
			}
			for _, prior := range profiles {
				for replace := range 2 {
					fmt.Fprintln(&input, method, prior, replace)
					if prior == 0 {
						tag := []int{1, 22}[replace]
						want = append(want, fmt.Sprintf("ok:%d:33|ok:%d:33", tag, tag))
					} else {
						tag := []int{0, 1, 11, 33}[prior]
						want = append(want, fmt.Sprintf("compressor already registered:%d:33|decompressor already registered:%d:33", tag, tag))
					}
				}
			}
		}
		for i, got := range check.LeanRows("godiff-zip-register-codecs", len(want), &input) {
			if got != want[i] {
				log.Fatalf("block starting at %d row %d: Lean got %q, want %q", start, i, got, want[i])
			}
		}
		total += len(want)
	}
	fmt.Printf("%d registration transitions per codec agree with Lean\n", total)
	if err := check.TestInPackage("archive/zip", "TestGoLeanRegisterCodecs",
		"difftest/archive/zip/register-codecs/testdata/register_test.go"); err != nil {
		log.Fatal(err)
	}
}
