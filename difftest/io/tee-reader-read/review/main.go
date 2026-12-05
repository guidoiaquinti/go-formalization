package main

import (
	"fmt"
	"log"
	"os/exec"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/io/tee-reader-read/"
	if err := check.TestInPackage("io", "TestGoLeanReviewTeePrefix", dir+"testdata/export_test.go", dir+"review/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
	proof := exec.Command("lake", "env", "lean", "--run", "../"+dir+"review/testdata/prefix.lean")
	proof.Dir = "lean"
	if output, err := proof.CombinedOutput(); err != nil {
		log.Fatalf("count-sensitive Lean control: %v\n%s", err, output)
	}
	fmt.Println("Go and Lean passed the exact-prefix control")
}
