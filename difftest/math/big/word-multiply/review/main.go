package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	M, A uint64
	X, Y []uint64
	Tag  int
	Want string
}

func main() {
	width := strconv.IntSize
	max := ^uint64(0) >> (64 - width)
	word := strconv.FormatUint(max, 10)
	penultimate := strconv.FormatUint(max-1, 10)
	third := strconv.FormatUint(max-2, 10)
	carryCase := strings.Join([]string{penultimate + ":1", word + ":0", word + ":0,0", word + ":0,0",
		"1:" + third + ",1", "1:" + third + ",1", "1:" + penultimate + ",0"}, "|")
	rows := []fixture{
		{max, max, []uint64{max, max}, []uint64{1, 0}, 2, carryCase},
		{3, 1, []uint64{5, 7}, []uint64{8, 9}, 4, "0:3|0:4|0:16,21|0:16,21|0:21,28|0:21,28|0:20,28"},
		{2, 7, nil, nil, 1, "0:14|0:15|7:|7:|7:|7:|0:"},
		{0, 5, []uint64{7, 11}, []uint64{13, 17}, 1, "0:0|0:1|0:5,0|0:5,0|0:12,11|0:12,11|0:7,11"},
	}
	f, err := os.CreateTemp("", "golean-review-word-multiply-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprint(&input, width, " ", r.M, " ", r.A, " ", r.Tag)
		for i, x := range r.X {
			fmt.Fprint(&input, " ", x, " ", r.Y[i])
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_WORD_MULTIPLY", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanWordMultiply", "difftest/math/big/word-multiply/testdata/multiply_test.go"))
	var counts [7]int
	for i, got := range check.LeanRows("godiff-math-big-word-multiply", len(rows), &input) {
		fields, want := strings.Split(got, "|"), strings.Split(rows[i].Want, "|")
		if len(fields) != len(counts) {
			log.Fatalf("row %d got %d fields", i+1, len(fields))
		}
		for j := range fields {
			if fields[j] != want[j] {
				counts[j]++
				fmt.Printf("row %d field %d: got %s, want %s\n", i+1, j+1, fields[j], want[j])
			}
		}
	}
	fmt.Printf("%d literal word multiplication fixtures, mismatches %v\n", len(rows), counts)
	if counts != [7]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
