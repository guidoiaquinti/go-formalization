package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/net/internal/socktest/cookie/testdata/cookie_test.go"
	if err := check.TestInPackage("net/internal/socktest", "TestGoLeanCookieControls", fixture); err != nil {
		log.Fatal(err)
	}
}
