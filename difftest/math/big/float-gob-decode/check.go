package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Seed, Precision, Mode int
	Bytes                 []byte
	Want                  string
}

func main() {
	file, err := os.CreateTemp("", "go-lean-float-gob-decode-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Seed, " ", c.Precision, " ", c.Mode)
			for _, b := range c.Bytes {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, result := range check.LeanRows("godiff-math-big-float-gob-decode", len(rows), &input) {
			rows[i].Want = result
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d float decoding fixtures\n", label, len(rows))
	}
	var fixed []fixture
	for seed := range 2 {
		for _, length := range []int{0, 1, 5, 6, 9, 10, 11, 17, 18, 19, 26} {
			for _, attribute := range []byte{0, 2, 3, 4, 6, 0xff} {
				for _, top := range []byte{0, 0x7f, 0x80, 0xff} {
					data := make([]byte, length)
					if length > 0 {
						data[0] = 1
					}
					if length > 1 {
						data[1] = attribute
					}
					if length > 5 {
						data[5] = 53
					}
					if length > 6 {
						data[6] = 0x80
					}
					if length > 10 {
						data[10] = top
					}
					fixed = append(fixed, fixture{Seed: seed, Bytes: data})
				}
			}
		}
	}
	// Exact, half-way, above-half, and carry cases, including exponent overflow.
	for _, prec := range []int{1, 2, 8, 32, 64, 65, 128} {
		for mode := range 8 {
			for _, lead := range []byte{0x80, 0xa0, 0xc0, 0xe0, 0xff} {
				for _, negative := range []byte{0, 1} {
					for _, exp := range [][]byte{{0, 0, 0, 1}, {0x7f, 0xff, 0xff, 0xff}} {
						data := []byte{1, 2 | negative, 0, 0, 0, 100}
						data = append(data, exp...)
						data = append(data, lead, 0, 0, 0, 0, 0, 0, 0)
						fixed = append(fixed, fixture{Seed: 1, Precision: prec, Mode: mode, Bytes: data})
					}
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				data := make([]byte, rng.Intn(38))
				rng.Read(data)
				if i%4 != 0 && len(data) > 0 {
					data[0] = 1
				}
				if i%4 == 1 && len(data) > 1 {
					data[1] = data[1]&^6 | 2
				}
				precision := 0
				if i%3 != 0 {
					precision = 1 + rng.Intn(150)
				}
				rows[i] = fixture{Seed: rng.Intn(2), Precision: precision, Mode: rng.Intn(8), Bytes: data}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_FLOAT_GOB_DECODE", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatGobDecode", "difftest/math/big/float-gob-decode/testdata/decode_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
