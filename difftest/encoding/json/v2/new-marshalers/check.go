package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/typedjoin"
)

func main() {
	if err := typedjoin.Run("godiff-json-v2-new-marshalers", "TestGoLeanNewMarshalers",
		"difftest/encoding/json/v2/new-typed-arshalers/testdata/join_test.go",
		"difftest/encoding/json/v2/new-marshalers/testdata/marshalers_test.go"); err != nil {
		log.Fatal(err)
	}
}
