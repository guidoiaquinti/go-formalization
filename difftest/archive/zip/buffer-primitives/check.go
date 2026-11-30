package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const target = "godiff-zip-buffer-primitives"

type fixture struct {
	Present bool
	Length  int
	Sub     int
	Word    uint64
	Storage []byte
	Want    [9]string
}

func boundaries() []fixture {
	rows := []fixture{{}, {Sub: -1}, {Sub: 1}}
	for capacity := 0; capacity <= 10; capacity++ {
		data := make([]byte, capacity)
		for i := range data {
			data[i] = byte(255 - 17*i)
		}
		for length := 0; length <= capacity; length++ {
			for _, count := range []int{math.MinInt, -1, 0, 1, length, length + 1, capacity, capacity + 1, math.MaxInt} {
				rows = append(rows, fixture{Present: true, Length: length, Sub: count,
					Word: 0xfedcba9876543210, Storage: data})
			}
		}
	}
	return rows
}

func main() {
	file, err := os.CreateTemp("", "golean-zip-buffer-*.gob")
	must(err)
	defer os.Remove(file.Name())
	output := bufio.NewWriter(file)
	encoder := gob.NewEncoder(output)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			present := 0
			if c.Present {
				present = 1
			}
			for tag := range c.Want {
				fmt.Fprint(&input, tag, " ", present, " ", c.Length, " ", c.Sub, " ", c.Word)
				for _, cell := range c.Storage {
					fmt.Fprint(&input, " ", cell)
				}
				fmt.Fprintln(&input)
			}
		}
		outputs := check.LeanRows(target, len(cases)*9, &input)
		for i := range cases {
			copy(cases[i].Want[:], outputs[i*9:i*9+9])
			must(encoder.Encode(cases[i]))
		}
		fmt.Printf("%s: %d modeled fixtures per method\n", label, len(cases))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 8 {
			rows := make([]fixture, 2500)
			for i := range rows {
				capacity := rng.Intn(21)
				present := rng.Intn(16) != 0
				if !present {
					capacity = 0
				}
				storage := make([]byte, capacity)
				rng.Read(storage)
				rows[i] = fixture{Present: present, Length: rng.Intn(capacity + 1),
					Sub: rng.Intn(capacity+6) - 2, Word: rng.Uint64(), Storage: storage}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(output.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_BUFFER_PRIMITIVES", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanBufferPrimitives",
		"difftest/archive/zip/buffer-primitives/testdata/primitives_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
