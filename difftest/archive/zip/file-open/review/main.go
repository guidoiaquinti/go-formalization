package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/archive/zip/file-open/testdata/control_test.go"
	if err := check.TestInPackage("archive/zip", "TestGoLeanFileOpenControl", fixture); err != nil {
		log.Fatal(err)
	}
}
