package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Kind, Width int
	Length, Capacity  int64
	From, To          int
	Want              string
}

func main() {
	const unchanged = "0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31"
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{Kind: 3, Width: 8, Length: 1, Capacity: 3, Want: "ok:24|ok:24"}, "ok:8|ok:8"},
		{fixture{Length: math.MaxInt64, Capacity: math.MaxInt64, Want: "ok:0|ok:0"}, "ok:0|len"},
		{fixture{Length: 1 << 32, Capacity: 1<<32 - 1, Want: "cap|cap"}, "cap|len"},
		{fixture{Kind: 2, Width: 8, Length: -1, Capacity: math.MaxInt64, Want: "len|len"}, "cap|cap"},
		{fixture{Kind: 2, Width: 8, Length: 1, Capacity: math.MaxInt64, Want: "cap|cap"}, "len|len"},
		{fixture{Kind: 1, Width: 1, Length: 1<<48 + 1, Capacity: 0, Want: "len|len"}, "cap|cap"},
		{fixture{Mode: 1, Kind: 3, Width: 8, Length: 4, Capacity: 2, Want: "1,2,0,0"}, "1,2"},
		{fixture{Mode: 1, Kind: 2, Width: 8, Length: 1, Capacity: 3, Want: "1"}, "1,2,3"},
		{fixture{Mode: 1, Length: -1, Capacity: 2, Want: "len"}, ""},
		{fixture{Mode: 2, Width: 0, Length: 2, Capacity: 3, From: 2, To: 4, Want: "2:" + unchanged}, "0:" + unchanged},
		{fixture{Mode: 2, Width: 2, Length: 2, Capacity: 3, From: 0, To: 1, Want: "2:0,0,1,2,3,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31"}, "2:0,0,0,0,0,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31"},
		{fixture{Mode: 2, Width: 1, Length: 1, Capacity: 3, From: 1, To: 0, Want: "1:1,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31"}, "1:" + unchanged},
		{fixture{Mode: 3, Want: "len"}, "cap"},
		{fixture{Mode: 4, Want: "cap"}, "len"},
	}
	f, err := os.CreateTemp("", "golean-slice-allocation-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	enc := gob.NewEncoder(f)
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		switch r.Mode {
		case 0, 1:
			fmt.Fprintln(&input, r.Mode, r.Width, r.Length, r.Capacity)
		case 2:
			fmt.Fprintln(&input, r.Mode, r.Width, r.Length, r.Capacity, r.From, r.To)
		case 3, 4:
			fmt.Fprintln(&input, r.Mode)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_SLICE_ALLOCATION", f.Name()))
	must(os.Setenv("GOLEAN_RUNTIME_SLICE_ALLOCATION_COUNT", strconv.Itoa(len(rows))))
	const dir = "difftest/runtime/slice-allocation/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanSliceAllocation", dir+"export_test.go", dir+"allocation_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-slice-allocation", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d got %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal allocation controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
