package main

import (
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	rows := check.LeanRows("godiff-json-legacy-options", 2, strings.NewReader("0\n1\n"))
	if err := os.Setenv("GOLEAN_JSON_LEGACY_OPTIONS", strings.Join(rows, "\n")); err != nil {
		log.Fatal(err)
	}
	if err := check.TestInPackage("encoding/json", "TestGoLeanLegacyOptions",
		"difftest/encoding/json/legacy-options/testdata/options_test.go"); err != nil {
		log.Fatal(err)
	}
}
