package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/path/chunks/control/testdata/chunks_test.go"
	const exports = "difftest/path/chunks/testdata/export_chunks_test.go"
	if err := check.TestInPackage("path", "TestGoLeanPathChunkControl", fixture, exports); err != nil {
		log.Fatal(err)
	}
}
