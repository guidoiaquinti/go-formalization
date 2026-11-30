package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	type fixture struct {
		Type int
		Want string
	}
	var wire bytes.Buffer
	const rows = 28
	for i := range rows {
		fmt.Fprintln(&wire, i)
	}
	f, err := os.CreateTemp("", "golean-interface-projection-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for i, got := range check.LeanRows("godiff-go-types-interface-projection", rows, &wire) {
		must(enc.Encode(fixture{i, got}))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INTERFACE_PROJECTION", f.Name()))
	must(os.Unsetenv("GOLEAN_INTERFACE_PROJECTION_COUNT"))
	must(check.TestInPackage("go/types", "TestGoLeanInterfaceProjection", "difftest/go/types/interface-projection/testdata/projection_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
