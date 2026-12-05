package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/profile-record-copy/"
	if err := check.TestInPackage("runtime", "TestGoLeanProfileRecordCopyReview",
		dir+"testdata/export_test.go", dir+"review/testdata/profile_record_copy_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
