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

type fixture struct {
	Raw                 uint64
	X, D                int64
	Exponent, Tag, Kind int
	Want                string
}

func main() {
	file, err := os.CreateTemp("", "golean-constant-fraction-parts-")
	must(err)
	defer os.Remove(file.Name())
	out := bufio.NewWriter(file)
	enc := gob.NewEncoder(out)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, row := range rows {
			n, d := normalize(row.X, row.D)
			fmt.Fprintln(&input, row.Raw, row.X, n, d, row.Exponent, row.Tag, row.Kind)
		}
		for i, got := range check.LeanRows("godiff-go-constant-fraction-parts", len(rows), &input) {
			row := rows[i]
			row.Want = got
			must(enc.Encode(row))
		}
		fmt.Printf("%s: %d observations\n", label, len(rows))
	}
	var edges []fixture
	for _, e := range []int{-4097, -4096, -4095, -63, -1, 0, 1, 63, 64, 4095, 4096, 4097} {
		for tag := range 7 {
			for kind := range 4 {
				for i, raw := range []uint64{0, 1, 1 << 63, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff0000000000001, 0xfff8000000000000, 0x7fefffffffffffff} {
					edges = append(edges, fixture{raw, []int64{0, -1, 1, math.MaxInt64, -3, math.MinInt64, 5, 6}[i], []int64{1, 2, 1, 5, 9, 2, 4, 3}[i], e, tag, kind, ""})
				}
			}
		}
	}
	compare("boundaries", edges)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = fixture{random.Uint64(), int64(random.Uint64()), 1 + random.Int63n(65535), random.Intn(255) - 127, random.Intn(7), random.Intn(4), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_FRACTION_PART_ROWS", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanFractionParts", "difftest/go/constant/fraction-parts/testdata/parts_test.go"))
}

func normalize(n, d int64) (int64, int64) {
	a, b := n%d, d
	if a < 0 {
		a = -a
	}
	for b != 0 {
		a, b = b, a%b
	}
	return n / a, d / a
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
