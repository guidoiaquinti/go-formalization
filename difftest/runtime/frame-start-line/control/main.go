package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("runtime", "TestGoLeanFrameStartLineControl",
		"difftest/runtime/frame-start-line/testdata/capture_test.go",
		"difftest/runtime/frame-start-line/control/testdata/frame_start_line_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
