package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const bridge = "difftest/reflect/cvt-bytes-string/testdata/bridge_test.go"
	const fixture = "difftest/reflect/cvt-bytes-string/review/testdata/snapshot_test.go"
	if err := check.TestInPackage("reflect", "TestGoLeanReviewCvtBytesString", bridge, fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("1 0 1\n2 0 0\n2 1 0 128 0\n1 0 0 88 128 0\n0 1 0 128 0\n0 1 0 81 0\n")
	want := []string{"1 0 0", "2 0 0", "2 1 0 128 0", "1 0 0 88 128 0", "0 1 0 128 0", "0 1 0 81 0"}
	for i, got := range check.LeanRows("godiff-reflect-cvt-bytes-string", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean conversion = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("6 independent reflect.cvtBytesString controls passed in Go and Lean")
}
