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
	X, Y           uint64
	Base, Exponent string
	LogModulus     uint
	Want           string
}

func main() {
	file, err := os.CreateTemp("", "golean-word-exponent-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&input, strconv.IntSize, c.X, c.Y, c.Base, c.Exponent, c.LogModulus)
		}
		for i, got := range check.LeanRows("godiff-math-big-word-exponent", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d word exponent rows\n", label, len(rows))
	}
	limit := new(big.Int).Lsh(big.NewInt(1), uint(strconv.IntSize))
	exponents := []string{"0", "1", new(big.Int).Sub(limit, big.NewInt(1)).String(), limit.String(), new(big.Int).Add(limit, big.NewInt(5)).String(),
		new(big.Int).Lsh(limit, uint(strconv.IntSize)+1).String(), "340282366920938463463374607431768211455"}
	widths := []uint{0, 1, 2, 3, 31, 32, 33, 63, 64, 65, 127, 128, 129, 257}
	wordMax := uint64(^uint(0))
	var fixed []fixture
	for _, base := range []string{"0", "1", "2", "3", "511", "512", "18446744073709551617"} {
		for _, exponent := range exponents {
			for _, width := range widths {
				index := len(fixed)
				x := []uint64{0, 1, 2, 3, wordMax, wordMax - 1}[index%6]
				y := []uint64{0, 1, 2, 3, 17, 64}[index/6%6]
				if index%11 == 0 && x <= 1 {
					y = wordMax
				}
				fixed = append(fixed, fixture{X: x, Y: y, Base: base, Exponent: exponent, LogModulus: width})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				value := func(n int) *big.Int {
					raw := make([]byte, n)
					_, _ = rng.Read(raw)
					return new(big.Int).SetBytes(raw)
				}
				base := value(rng.Intn(34))
				exponent := value(rng.Intn(42))
				width := widths[rng.Intn(len(widths))]
				rows[i] = fixture{X: rng.Uint64() & wordMax, Y: uint64(rng.Intn(29)), Base: base.String(), Exponent: exponent.String(), LogModulus: width}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_WORD_EXPONENT", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanWordExponent", "difftest/math/big/word-exponent/testdata/exponent_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
