package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	LeftMethods, RightMethods, Comparable, Seen int
	Left, Right                                 []int
	Want                                        string
}

func main() {
	rows := []struct {
		row
		reject string
	}{
		{row{Comparable: 1, LeftMethods: 2, Seen: 1, Want: "∅|false|----|true"}, "{comparable; func p.A(); func p.b(x int) bool}|true|----|true"},
		{row{Left: []int{1}, Right: []int{1}, Seen: 1, Want: "𝓤|false|----|true"}, "𝓤|true|----|true"},
		{row{Left: []int{1}, Right: []int{1}, Comparable: 1, LeftMethods: 2, Seen: 1, Want: "{comparable; func p.A(); func p.b(x int) bool}|true|----|true"}, "{comparable; func p.b(x int) bool; func p.A(); 𝓤}|true|----|false"},
		{row{Left: []int{2, 4}, Right: []int{3}, Seen: 1, Want: "{int | []int}|false|11--|false"}, "{int | []int}|false|11--|true"},
		{row{Left: []int{4, 6}, Right: []int{1}, Seen: 1, Want: "{[]int | p.A}|false|-1--|true"}, "{[]int | p.A}|false|-11-|true"},
		{row{Left: []int{4, 6}, Right: []int{1}, Seen: 2, Want: "{[]int | p.A}|true|-11-|true"}, "{[]int | p.A}|false|-1--|true"},
		{row{Left: []int{4, 6}, Right: []int{1}, Seen: 3, Want: "{[]int | p.A}|false|-1--|true"}, "{[]int | p.A}|true|-01-|true"},
		{row{Left: []int{2, 0}, Right: []int{1}, Seen: 1, Want: "{int | ∅}|panic|1---|true"}, "{int | ∅}|false|1---|true"},
		{row{Left: []int{7}, Right: []int{7}, Comparable: 1, LeftMethods: 2, Seen: 1, Want: "{comparable; func p.A(); func p.b(x int) bool; *[]int}|true|---1|true"}, "{comparable; func p.A(); func p.b(x int) bool; *[]int}|true|---1|false"},
	}

	f, err := os.CreateTemp("", "golean-typeset-metadata-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.row))
		fmt.Fprint(&input, r.LeftMethods, " ", r.RightMethods, " ", r.Comparable, " ", r.Seen, " ", len(r.Left))
		for _, xs := range [][]int{r.Left, r.Right} {
			for _, id := range xs {
				fmt.Fprint(&input, " ", id)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPESET_METADATA", f.Name()))
	must(os.Setenv("GOLEAN_TYPESET_METADATA_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanTypeSetMetadata", "difftest/go/types/typeset-metadata/testdata/set_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-typeset-metadata", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal type-set metadata controls rejected %d altered outcomes\n", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
