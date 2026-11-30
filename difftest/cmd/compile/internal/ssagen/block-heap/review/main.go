package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	I, J, Extra, Spare int
	Depth              [4]int32
	Values             []int
	Want               string
}

func main() {
	rows := []fixture{
		{0, 0, 8, 0, [4]int32{}, nil, "0|-|-|8:false|-"},
		{0, 0, 3, 2, [4]int32{}, nil, "0|-|-|3:true|-"},
		{0, 1, 8, 2, [4]int32{-7, 9, 0, 0}, []int{4, 0, 1}, "3|false|0,4,1|4,0,1,8:true|1:4,0"},
		{0, 1, 2, 0, [4]int32{0, 0, math.MinInt32, math.MaxInt32}, []int{7, 2}, "2|true|2,7|7,2,2:false|2:7"},
		{1, 0, 1, 1, [4]int32{0, 0, math.MinInt32, math.MaxInt32}, []int{7, 2}, "2|false|2,7|7,2,1:true|2:7"},
		{0, 0, 0, 0, [4]int32{0, 0, -1, 0}, []int{2}, "1|false|2|2,0:false|2:"},
	}
	f, err := os.CreateTemp("", "golean-review-block-heap-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprint(&input, r.I, " ", r.J, " ", r.Extra, " ", r.Spare)
		for _, depth := range r.Depth {
			fmt.Fprint(&input, " ", depth)
		}
		for _, id := range r.Values {
			fmt.Fprint(&input, " ", id)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_BLOCK_HEAP", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ssagen", "TestGoLeanBlockHeap", "difftest/cmd/compile/internal/ssagen/block-heap/testdata/heap_test.go"))
	var counts [5]int
	for i, got := range check.LeanRows("godiff-compiler-block-heap", len(rows), &input) {
		fields, want := strings.Split(got, "|"), strings.Split(rows[i].Want, "|")
		if len(fields) != len(want) {
			log.Fatalf("row %d got %d fields", i+1, len(fields))
		}
		for j, field := range fields {
			if field != want[j] {
				counts[j]++
				fmt.Printf("row %d field %d: got %q, want %q\n", i+1, j+1, field, want[j])
			}
		}
	}
	fmt.Printf("%d literal block-heap fixtures, mismatches %v\n", len(rows), counts)
	if counts != [5]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
