package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("runtime", "TestGoLeanInlineMarkerControl",
		"difftest/runtime/function-inlined/control/testdata/control_capture_test.go",
		"difftest/runtime/function-inlined/control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
