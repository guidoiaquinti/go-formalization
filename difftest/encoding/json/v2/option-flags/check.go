package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Enabled bool
	Want    string
}

func main() {
	f, err := os.CreateTemp("", "go-lean-jsonv2-option-flags-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	flags := []bool{false, true}
	for i, result := range check.LeanRows("godiff-jsonv2-option-flags", len(flags), strings.NewReader("0\n1\n")) {
		must(enc.Encode(row{flags[i], result}))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_OPTION_FLAGS", f.Name()))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanOptionFlags", "difftest/encoding/json/v2/option-flags/testdata/flags_test.go"))
	fmt.Println("all two boolean values and default options compared")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
