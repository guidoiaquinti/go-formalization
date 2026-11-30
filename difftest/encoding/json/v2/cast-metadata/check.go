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
	From, To, Req, Mask, Marshal int
	Want                         string
}

func main() {
	f, err := os.CreateTemp("", "golean-jsonv2-cast-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	for from := range 22 {
		var rows []row
		var wire bytes.Buffer
		for to := range 22 {
			for _, req := range []int{0, 1, 2, 21} {
				for mask := range 16 {
					for marshal := range 2 {
						rows = append(rows, row{From: from, To: to, Req: req, Mask: mask, Marshal: marshal})
						fmt.Fprintln(&wire, from, to, req, mask, marshal)
					}
				}
			}
		}
		for i, got := range check.LeanRows("godiff-jsonv2-cast-metadata", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_CAST", f.Name()))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanCastMetadata", "difftest/encoding/json/v2/cast-metadata/testdata/cast_test.go"))
	fmt.Println("61,952 exhaustive type/flag combinations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
