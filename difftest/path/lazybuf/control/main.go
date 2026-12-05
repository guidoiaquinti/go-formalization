package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/path/lazybuf/control/testdata/lazybuf_test.go"
	const exports = "difftest/path/lazybuf/testdata/export_lazybuf_test.go"
	if err := check.TestInPackage("path", "TestGoLeanLazybufControl", fixture, exports); err != nil {
		log.Fatal(err)
	}
}
