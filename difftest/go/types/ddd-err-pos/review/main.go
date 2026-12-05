package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/ddd-err-pos/review/testdata/position_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanDddErrPosReview", fixture); err != nil {
		log.Fatal(err)
	}
	want := []string{"14:14:14", "0:0:0", "50:50:50"}
	for i, got := range check.LeanRows("godiff-go-types-ddd-err-pos", len(want), strings.NewReader("14\n0\n50\n")) {
		if got != want[i] {
			log.Fatalf("Lean point span row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed three ellipsis point-span controls.")
}
