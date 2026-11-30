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
	Z, X, Y, Want       string
	M, N, Cap, Nil, Tag int
	Stack               bool
}

func main() {
	width := strconv.IntSize
	rows := []fixture{
		{Z: "9", X: "-3", Y: "7", M: 1, N: 1, Cap: 4, Want: "true:1:4:false:true:21:21|3:3"},
		{Z: "3", X: "-3", Y: "-3", M: 1, N: 1, Cap: 4, Tag: 4, Stack: true, Want: "false:1:4:false:true:9:9|3:3"},
		{Z: "9", X: "-3", Y: "0", M: 1, Cap: 4, Want: "false:0:4:false:true:9:9|3:3"},
		{Z: "9", X: "18528729602926038511", Y: "0", M: (65 + width - 1) / width, Cap: 4, Want: "false:0:4:false:true:9:9|2309737967:81985529216486895"},
		{Z: "0", X: "0", Y: "0", Nil: 1, Want: "false:0:0:true:true:0:0|0:0"},
	}
	f, err := os.CreateTemp("", "golean-review-int-mul-low-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprintln(&input, width, r.Z, r.Cap, r.Nil, r.X, r.M, r.Y, r.N, r.Tag)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INT_MUL_LOW", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntMulLow", "difftest/math/big/int-mul-low/testdata/mul_test.go"))
	var counts [5]int
	for i, got := range check.LeanRows("godiff-math-big-int-mul-low", len(rows), &input) {
		cells := strings.Split(got, "|")
		want := strings.Split(rows[i].Want, "|")
		if len(cells) != 3 {
			log.Fatalf("row %d has %d outputs", i+1, len(cells))
		}
		if cells[0] != want[0] {
			counts[0]++
			fmt.Printf("row %d product: got %s, want %s\n", i+1, cells[0], want[0])
		}
		expected := strings.Split(want[1], ":")
		for j, pair := range cells[1:] {
			parts := strings.Split(pair, ":")
			if len(parts) != 2 {
				log.Fatalf("invalid projection %s", pair)
			}
			for k, value := range parts {
				if value != expected[k] {
					counts[1+j*2+k]++
					fmt.Printf("row %d projection %d: got %s, want %s\n", i+1, j*2+k, value, expected[k])
				}
			}
		}
	}
	fmt.Printf("%d literal integer multiplication fixtures, mismatches %v\n", len(rows), counts)
	if counts != [5]int{} {
		os.Exit(1)
	}
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
