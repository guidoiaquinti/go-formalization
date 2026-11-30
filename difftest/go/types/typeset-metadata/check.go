package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	LeftMethods, RightMethods, Comparable, Seen int
	Left, Right                                 []int
	Want                                        string
}

func main() {
	short := [][]int{nil}
	for x := range 8 {
		short = append(short, []int{x})
		for y := range 8 {
			short = append(short, []int{x, y})
		}
	}
	var rows []row
	for i, left := range short {
		for j, right := range short {
			for mode := range 4 {
				for flag := range 2 {
					rows = append(rows, row{LeftMethods: i % 4, RightMethods: j % 4, Comparable: flag, Seen: mode, Left: left, Right: right})
				}
			}
		}
	}
	var wire bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&wire, r.LeftMethods, " ", r.RightMethods, " ", r.Comparable, " ", r.Seen, " ", len(r.Left))
		for _, list := range [][]int{r.Left, r.Right} {
			for _, id := range list {
				fmt.Fprint(&wire, " ", id)
			}
		}
		fmt.Fprintln(&wire)
	}
	f, err := os.CreateTemp("", "golean-typeset-metadata-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	for i, got := range check.LeanRows("godiff-go-types-typeset-metadata", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Unsetenv("GOLEAN_TYPESET_METADATA_COUNT"))
	must(os.Setenv("GOLEAN_TYPESET_METADATA", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanTypeSetMetadata", "difftest/go/types/typeset-metadata/testdata/set_test.go"))
	fmt.Printf("%d direct typeset-metadata rows\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
