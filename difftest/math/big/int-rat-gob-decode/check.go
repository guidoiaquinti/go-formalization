package main

import (
	"bufio"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Seed  int
	Bytes []byte
	Want  string
}

func main() {
	file, err := os.CreateTemp("", "golean-int-rat-decode-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, c := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Seed)
			for _, b := range c.Bytes {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-math-big-int-rat-gob-decode", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Gob decoder rows\n", label, len(rows))
	}
	var fixed []fixture
	for seed := range 3 {
		fixed = append(fixed, fixture{Seed: seed})
		for flag := range 256 {
			for _, tail := range [][]byte{
				nil, {0}, {0, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 0, 5}, {0, 0, 0, 1, 0},
				{0, 0, 0, 1, 6, 12}, {0, 0, 0, 2, 1}, {0x7f, 0xff, 0xff, 0xfb}, {0xff, 0xff, 0xff, 0xff},
			} {
				buf := append([]byte{byte(flag)}, tail...)
				fixed = append(fixed, fixture{Seed: seed, Bytes: buf})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				buf := make([]byte, rng.Intn(73))
				_, _ = rng.Read(buf)
				if len(buf) > 0 && i%3 != 0 {
					buf[0] = 2 | byte(rng.Intn(2))
				}
				if len(buf) >= 5 && i%3 == 1 {
					binary.BigEndian.PutUint32(buf[1:], uint32(rng.Intn(len(buf)-3)))
				}
				rows[i] = fixture{Seed: rng.Intn(3), Bytes: buf}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_INT_RAT_GOB", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntRatGobDecode", "difftest/math/big/int-rat-gob-decode/testdata/decode_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
