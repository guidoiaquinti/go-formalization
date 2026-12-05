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
	var versions []uint32
	add := func(v uint32) {
		fmt.Fprintln(&input, v)
		versions = append(versions, v)
	}
	for v := range 256 {
		add(uint32(v))
	}
	add(1 << 31)
	add(^uint32(0))
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(random.Uint32())
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-reader-version", len(versions), &input) {
		if want := fmt.Sprintf("%d %d", versions[i], versions[i]); got != want {
			log.Fatalf("stored version %s: Lean returned %q", want, got)
		}
	}
	const fixture = "difftest/internal/trace/raw/reader-version/testdata/reader_version_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanReaderVersion", fixture); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Go and Lean preserved %d stored versions for each reader type\n", len(versions))
}
