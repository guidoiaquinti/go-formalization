package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/index-local/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanIndexLocal",
		dir+"local_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	const count, base, stride = 1 << 16, 4096, 128
	var input bytes.Buffer
	for i := range count {
		fmt.Fprintln(&input, strconv.IntSize, base, i, stride)
	}
	for i, got := range check.LeanRows("godiff-sync-index-local", count, &input) {
		want := strconv.Itoa(base + i*stride)
		if got != want {
			log.Fatalf("index %d: Lean returned %q, want %s", i, got, want)
		}
	}
	fmt.Printf("Go and Lean matched the address specification for all %d array indices\n", count)
}
