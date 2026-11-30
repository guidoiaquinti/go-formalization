package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Raw         []byte
	Count       int
	Nil, Sticky bool
	Want        string
}

func octets(raw string) string {
	parts := make([]string, len(raw))
	for i := range parts {
		parts[i] = strconv.Itoa(int(raw[i]))
	}
	return strings.Join(parts, ",")
}

func main() {
	little4 := uint32(0x80030201)
	cases := []fixture{
		{Raw: []byte{1, 2, 3, 128, 0, 255, 4, 5}, Count: 2, Sticky: true, Want: fmt.Sprintf("data:1,2:data:3,128,0,255,4,5:true|data:1,2,3,128,0,255,4,5:nil:true|16909184:data:0,255,4,5:true|%d:data::true|1:data:2,3,128,0,255,4,5:true|513|%d|1,2,3,128", uint64(0x0102038000ff0405), int(little4))},
		{Raw: []byte{0, 255, 128, 1}, Count: -1, Want: "panic:data:0,255,128,1:false|data:0,255,128,1:nil:false|16744449:data::false|bad:nil:true|0:data:255,128,1:false|65280|25231104|"},
		{Nil: true, Want: "nil:nil:false|nil:nil:false|bad:nil:true|bad:nil:true|bad:nil:true|0|0|"},
		{Count: 1, Want: "nil:nil:true|data::nil:false|bad:nil:true|bad:nil:true|bad:nil:true|0|0|"},
	}
	f, err := os.CreateTemp("", "golean-review-data-reader-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	for i := range cases {
		c := &cases[i]
		c.Want += "|" + octets("time: file "+string(c.Raw)+" is too large")
		nilInput, sticky := 0, 0
		if c.Nil {
			nilInput = 1
		}
		if c.Sticky {
			sticky = 1
		}
		fmt.Fprint(&input, strconv.IntSize, " ", c.Count, " ", nilInput, " ", sticky)
		for _, b := range c.Raw {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_DATA_READER", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanDataReader", "difftest/time/data-reader/testdata/export_test.go", "difftest/time/data-reader/testdata/reader_test.go"))
	var mismatches [9]int
	for i, got := range check.LeanRows("godiff-time-data-reader", len(cases), &input) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		mutants := [9]string{"nil:nil:false", "nil:nil:false", "bad:nil:true", "bad:nil:true", "bad:nil:true", "0", "0", octets(string(cases[i].Raw)), octets("time: file is too large")}
		for j, field := range strings.Split(got, "|") {
			if field != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [9]int{3, 3, 2, 1, 2, 2, 2, 2, 4}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
