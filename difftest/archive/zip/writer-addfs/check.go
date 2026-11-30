package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Target, Payload int
	Want                  string
}

func main() {
	var input bytes.Buffer
	var rows []fixture
	for mode := range 10 {
		for target := range 6 {
			for payload := range 4 {
				rows = append(rows, fixture{Mode: mode, Target: target, Payload: payload})
				fmt.Fprintln(&input, mode, target, payload)
			}
		}
	}
	file, err := os.CreateTemp("", "go-lean-writer-addfs-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	for i, got := range check.LeanRows("godiff-zip-writer-addfs", len(rows), &input) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_WRITER_ADDFS", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanWriterAddFS", "difftest/archive/zip/writer-addfs/testdata/addfs_test.go"))
	fmt.Printf("%d exhaustive walk-script fixtures\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
