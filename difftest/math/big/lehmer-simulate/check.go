package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	A, B, Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-lehmer-simulate-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprintln(&input, strconv.IntSize, row.A, row.B)
		}
		for i, got := range check.LeanRows("godiff-math-big-lehmer-simulate", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lehmer simulation rows\n", label, len(rows))
	}

	radix := new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)
	var operands []*big.Int
	for _, width := range []int{strconv.IntSize, strconv.IntSize + 1, 2*strconv.IntSize - 1, 2 * strconv.IntSize, 2*strconv.IntSize + 1, 3 * strconv.IntSize} {
		base := new(big.Int).Lsh(big.NewInt(1), uint(width))
		for _, offset := range []int64{-1, 0, 1, 7, 257} {
			n := new(big.Int).Add(base, big.NewInt(offset))
			if n.Cmp(radix) >= 0 {
				operands = append(operands, n)
			}
		}
	}
	pair := func(a, b *big.Int) fixture {
		if a.Cmp(b) < 0 {
			a, b = b, a
		}
		return fixture{A: a.String(), B: b.String()}
	}
	var fixed []fixture
	for i, a := range operands {
		for _, b := range operands[:i+1] {
			fixed = append(fixed, pair(a, b))
		}
	}
	a, b := new(big.Int).Set(radix), new(big.Int).Add(radix, big.NewInt(1))
	for range 320 {
		fixed = append(fixed, pair(a, b))
		a, b = b, new(big.Int).Add(a, b)
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		natural := func(bytes int) *big.Int {
			raw := make([]byte, bytes)
			_, err := rng.Read(raw)
			must(err)
			value := new(big.Int).SetBytes(raw)
			return value.SetBit(value, 8*bytes, 1)
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				bytes := strconv.IntSize/8 + rng.Intn(120)
				a, b := natural(bytes), natural(bytes)
				switch i % 4 {
				case 0:
					a.Lsh(a, uint(strconv.IntSize+rng.Intn(3)))
				case 1:
					a.Add(b, big.NewInt(int64(rng.Intn(1024))))
				case 2:
					a.Lsh(a, uint(rng.Intn(4*strconv.IntSize)))
				}
				rows[i] = pair(a, b)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_LEHMER_SIMULATE", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanLehmerSimulate", "difftest/math/big/lehmer-simulate/testdata/simulate_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
