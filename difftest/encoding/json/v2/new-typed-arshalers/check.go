package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/typedjoin"
)

func main() {
	if err := typedjoin.Run("godiff-json-v2-new-typed-arshalers", "TestGoLeanNewTypedArshalers",
		"difftest/encoding/json/v2/new-typed-arshalers/testdata/join_test.go"); err != nil {
		log.Fatal(err)
	}
}
