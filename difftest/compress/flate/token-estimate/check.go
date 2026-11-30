package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Log     bool
	Word    uint32
	Count   uint16
	Filled  int
	Cells   []uint16
	Want    string
	Predict string
}

func main() {
	var cases []fixture
	for exponent := uint32(0); exponent < 256; exponent++ {
		for _, significand := range []uint32{0, 1, 2, 0x1fffff, 0x400000, 0x7ffffe, 0x7fffff} {
			for _, sign := range []uint32{0, 1 << 31} {
				cases = append(cases, fixture{Log: true, Word: sign | exponent<<23 | significand})
			}
		}
	}
	for _, occurrences := range []uint16{0, 1, 2, 7, 127, 255, 32768, 65535} {
		for _, index := range []int{0, 1, 255, 256, 286, 287, 288, 317, 318, 319} {
			c := fixture{Count: occurrences, Cells: make([]uint16, 320)}
			c.Cells[index] = occurrences
			switch {
			case occurrences == 0:
				c.Predict = "0"
			case index < 256:
				c.Predict = strconv.Itoa(15 + int(occurrences))
			default:
				c.Predict = "15"
			}
			cases = append(cases, c)
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := 0; i < 20_000; i++ {
			if i%2 == 0 {
				cases = append(cases, fixture{Log: true, Word: r.Uint32()})
				continue
			}
			c := fixture{Count: uint16(r.Uint32()), Filled: r.Intn(131072) - 65536, Cells: make([]uint16, 320)}
			for range 1 + r.Intn(100) {
				c.Cells[r.Intn(len(c.Cells))] = uint16(r.Uint32()) >> (i % 12)
			}
			if int(c.Count)+c.Filled <= 0 {
				c.Predict = "0"
			}
			cases = append(cases, c)
		}
	}
	fused := 0
	if runtime.GOARCH == "arm64" {
		fused = 1
	}
	var in bytes.Buffer
	for _, c := range cases {
		if c.Log {
			fmt.Fprintln(&in, 0, fused, c.Word)
			continue
		}
		fmt.Fprint(&in, 1, " ", fused, " ", c.Count, " ", c.Filled)
		for _, v := range c.Cells {
			fmt.Fprint(&in, " ", v)
		}
		fmt.Fprintln(&in)
	}
	for i, row := range check.LeanRows("godiff-flate-token-estimate", len(cases), &in) {
		c := &cases[i]
		c.Want = row
		if c.Predict != "" && c.Predict != row {
			log.Fatalf("row %d: Lean %q independent expectation %q", i, row, c.Predict)
		}
	}
	f, err := os.CreateTemp("", "flate-token-estimate-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_FLATE_TOKEN_ESTIMATE", f.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanTokenEstimate", "difftest/compress/flate/token-estimate/testdata/token_estimate_test.go"))
	fmt.Printf("%d token estimate observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
