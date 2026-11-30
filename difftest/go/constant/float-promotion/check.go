package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const target = "godiff-go-constant-float-promotion"

type row struct {
	Integer, Numerator, Denominator, Want string
}

func fixture(integer, n, d *big.Int) row {
	r := new(big.Rat).SetFrac(n, d)
	return row{Integer: integer.String(), Numerator: r.Num().String(), Denominator: r.Denom().String()}
}

func boundaries() []row {
	var rows []row
	for _, bits := range []uint{0, 1, 63, 64, 510, 511, 512, 513, 514, 4095, 4096} {
		scale := new(big.Int).Lsh(big.NewInt(1), bits)
		for _, shift := range []uint{1, 2, 3, 4} {
			d := new(big.Int).Lsh(big.NewInt(1), shift)
			for delta := int64(-5); delta <= 5; delta++ {
				n := new(big.Int).Add(scale, big.NewInt(delta))
				rows = append(rows, fixture(n, n, d), fixture(new(big.Int).Neg(n), n, scale))
			}
		}
	}
	// Add non-dyadic inputs and exact ties on either side of a 512-bit grid point.
	for _, delta := range []int64{-3, -2, -1, 0, 1, 2, 3, 5, 7} {
		top := new(big.Int).Lsh(big.NewInt(1), 513)
		n := new(big.Int).Add(top, big.NewInt(delta))
		rows = append(rows, fixture(n, n, big.NewInt(3)), fixture(n.Neg(n), n, big.NewInt(4)))
	}
	return rows
}

func main() {
	file, err := os.CreateTemp("", "golean-constant-float-promotion-*.gob")
	must(err)
	defer os.Remove(file.Name())
	buffer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(buffer)
	compare := func(label string, rows []row) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, c.Integer, c.Numerator, c.Denominator)
		}
		for i, result := range check.LeanRows(target, len(rows), &input) {
			rows[i].Want = result
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				n := new(big.Int).SetUint64(rng.Uint64())
				n.Lsh(n, uint(rng.Intn(600)))
				n.Add(n, new(big.Int).SetUint64(rng.Uint64()))
				if rng.Intn(2) == 0 {
					n.Neg(n)
				}
				d := new(big.Int).SetUint64(rng.Uint64() | 1)
				d.Lsh(d, uint(rng.Intn(650)))
				rows[i] = fixture(n, n, d)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buffer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_FLOAT_PROMOTION", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanFloatPromotion", "difftest/go/constant/float-promotion/testdata/promotion_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
