package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Word, BitIndex, Low, First, Second uint64
	Initial, Index, Query              int
	Want                               string
}

func main() {
	f, err := os.CreateTemp("", "go-lean-jsonv2-uint-set-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []row) {
		var wire bytes.Buffer
		for _, r := range rows {
			fmt.Fprintln(&wire, r.Word, r.BitIndex, r.Low, r.First, r.Second, r.Initial, r.Index, r.Query)
		}
		for i, got := range check.LeanRows("godiff-jsonv2-uint-set", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d JSON uint-set cases\n", label, len(rows))
	}
	var fixed []row
	for _, i := range []int{0, 1, 62, 63, 64, 65, 127, 128, 129, 191, 192, 255, 256, 639, 640, 703} {
		for _, j := range []int{0, 63, 64, 127, 128, 191, 192, 640, 703} {
			for _, bit := range []uint64{0, 1, 63, 64, 65, 127, 1 << 63, ^uint64(0)} {
				for n := range 3 {
					fixed = append(fixed, row{Word: 0x8000000000000001, BitIndex: bit, Low: 0x8000000000000001, First: 1, Second: 2, Initial: n, Index: i, Query: j})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				bit := rng.Uint64()
				if i%2 == 0 {
					bit = uint64(rng.Intn(70))
				}
				rows[i] = row{Word: rng.Uint64(), BitIndex: bit, Low: rng.Uint64(), First: rng.Uint64(), Second: rng.Uint64(), Initial: rng.Intn(3), Index: rng.Intn(704), Query: rng.Intn(704)}
				if i%3 == 0 {
					rows[i].Query = rows[i].Index
				}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_UINT_SET", f.Name()))
	must(os.Unsetenv("GOLEAN_JSONV2_UINT_SET_COUNT"))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanUIntSet", "difftest/encoding/json/v2/uint-set/testdata/uint_set_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
