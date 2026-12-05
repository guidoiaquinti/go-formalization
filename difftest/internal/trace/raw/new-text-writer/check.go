package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input bytes.Buffer
	var want []string
	add := func(v uint32) {
		for _, failed := range []int{0, 1} {
			for _, count := range []int{0, 1, len(fmt.Sprintf("Trace Go1.%d\n", v))} {
				fmt.Fprintf(&input, "%d %d %d\n", v, count, failed)
				row := "- true"
				if failed == 0 {
					row = fmt.Sprintf("%d false", v)
				}
				want = append(want, row)
			}
		}
	}
	for v := range 256 {
		add(uint32(v))
	}
	add(^uint32(0))
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 3000 {
			add(random.Uint32())
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-new-text-writer", len(want), &input) {
		if got != want[i] {
			log.Fatalf("case %d: Lean returned %q, want %q", i, got, want[i])
		}
	}
	const fixture = "difftest/internal/trace/raw/new-text-writer/testdata/new_text_writer_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanNewTextWriter", fixture); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Go and Lean matched the text writer constructor contract on %d cases\n", len(want))
}
