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
			for _, count := range []int{0, 1, len(fmt.Sprintf("go 1.%d trace\x00\x00\x00", v))} {
				fmt.Fprintf(&input, "%d %d %d\n", v, count, failed)
				table := uint32(0)
				switch v {
				case 22, 23, 25, 26:
					table = v
				}
				want = append(want, fmt.Sprintf("%d %d 0 %t", v, table, failed != 0))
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
	for i, got := range check.LeanRows("godiff-trace-raw-new-writer", len(want), &input) {
		if got != want[i] {
			log.Fatalf("case %d: Lean returned %q, want %q", i, got, want[i])
		}
	}
	const fixture = "difftest/internal/trace/raw/new-writer/testdata/new_writer_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanNewWriter", fixture); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Go and Lean matched the binary writer constructor contract on %d cases\n", len(want))
}
