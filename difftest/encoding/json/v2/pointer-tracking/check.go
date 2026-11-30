package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Mode, A, B, C int
	Want          string
}

func main() {
	f, err := os.CreateTemp("", "golean-jsonv2-pointer-tracking-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	for mode := range 4 {
		var rows []row
		var wire bytes.Buffer
		for a := range 14 {
			for b := range 14 {
				for c := range 14 {
					rows = append(rows, row{Mode: mode, A: a, B: b, C: c})
					fmt.Fprintln(&wire, mode, a, b, c)
				}
			}
		}
		for i, got := range check.LeanRows("godiff-jsonv2-pointer-tracking", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSON_POINTER_TRACKING", f.Name()))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanPointerTracking", "difftest/encoding/json/v2/pointer-tracking/testdata/pointer_test.go"))
	fmt.Println("10,976 exhaustive key combinations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
