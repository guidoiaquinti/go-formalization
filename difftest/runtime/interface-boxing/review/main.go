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
	Value, Other                 uint64
	PointerPresent, SlicePresent bool
	Capacity                     int
	Bytes                        []byte
	Want                         string
}

type control struct {
	fixture
	index int
	wrong string
}

func main() {
	const nilRow = "0:0:0|0:0:0|0:0:0|allocated:0:nil|allocated:0:9|zero:false:|zero:false:nil"
	const bigRow = "255:0:255|allocated:65791|allocated:65791|allocated:65791:77|allocated:65791:77|allocated:true:255,0|allocated:true:5:255,0"
	const wideRow = "255:0:255|255:0:255|allocated:4294967551|allocated:4294967551:nil|allocated:4294967551:7|zero:false:|allocated:true:0:"
	rows := []control{
		{fixture{Other: 9, Want: nilRow}, 3, "allocated:0:9"},
		{fixture{Other: 9, Want: nilRow}, 5, "allocated:false:"},
		{fixture{Other: 9, Want: nilRow}, 6, "allocated:true:0:"},
		{fixture{Value: 65791, Other: 77, PointerPresent: true, SlicePresent: true, Capacity: 5, Bytes: []byte{255, 0}, Want: bigRow}, 0, "allocated:255"},
		{fixture{Value: 65791, Other: 77, PointerPresent: true, SlicePresent: true, Capacity: 5, Bytes: []byte{255, 0}, Want: bigRow}, 1, "255:0:255"},
		{fixture{Value: 65791, Other: 77, PointerPresent: true, SlicePresent: true, Capacity: 5, Bytes: []byte{255, 0}, Want: bigRow}, 3, "allocated:65791:nil"},
		{fixture{Value: 65791, Other: 77, PointerPresent: true, SlicePresent: true, Capacity: 5, Bytes: []byte{255, 0}, Want: bigRow}, 4, "allocated:65791:65791"},
		{fixture{Value: 65791, Other: 77, PointerPresent: true, SlicePresent: true, Capacity: 5, Bytes: []byte{255, 0}, Want: bigRow}, 5, "allocated:false:239,191,189,0"},
		{fixture{Value: 65791, Other: 77, PointerPresent: true, SlicePresent: true, Capacity: 5, Bytes: []byte{255, 0}, Want: bigRow}, 6, "allocated:true:2:255,0"},
		{fixture{Value: 4294967551, Other: 7, SlicePresent: true, Want: wideRow}, 2, "255:0:255"},
		{fixture{Value: 4294967551, Other: 7, SlicePresent: true, Want: wideRow}, 6, "zero:false:nil"},
	}
	f, err := os.CreateTemp("", "golean-boxing-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, row.Value, " ", row.Other, " ", bit(row.PointerPresent), " ", bit(row.SlicePresent), " ", row.Capacity)
		for _, b := range row.Bytes {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_INTERFACE_BOXING", f.Name()))
	must(os.Setenv("GOLEAN_RUNTIME_INTERFACE_BOXING_COUNT", strconv.Itoa(len(rows))))
	const base = "difftest/runtime/interface-boxing/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanInterfaceBoxing", base+"export_test.go", base+"boxing_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-interface-boxing", len(rows), &input) {
		row := rows[i]
		expected := strings.Split(row.Want, "|")
		if expected[row.index] == row.wrong || got != row.Want {
			log.Fatalf("row %d got %q, want %q, rejected field %d = %q", i, got, row.Want, row.index, row.wrong)
		}
	}
	fmt.Printf("%d literal runtime boxing controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
