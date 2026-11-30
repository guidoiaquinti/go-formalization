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
	Words         int
	X, Y, M, Want string
	K             uint64
}

func main() {
	file, err := os.CreateTemp("", "golean-montgomery-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprintln(&input, strconv.IntSize, row.Words, row.X, row.Y, row.M, row.K)
		}
		for i, got := range check.LeanRows("godiff-math-big-montgomery", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Montgomery multiplication rows\n", label, len(rows))
	}
	radix := new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)
	wordMax := uint64(^uint(0))
	inverseMultiplier := func(m *big.Int) uint64 {
		inverse := new(big.Int).ModInverse(m, radix)
		if inverse == nil {
			return 0
		}
		return inverse.Neg(inverse).Mod(inverse, radix).Uint64()
	}
	fixed := []fixture{{X: "0", Y: "0", M: "0"}}
	for words := 1; words <= 4; words++ {
		limit := new(big.Int).Lsh(big.NewInt(1), uint(words*strconv.IntSize))
		values := []*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(2), big.NewInt(7), new(big.Int).Rsh(limit, 1)}
		for _, distance := range []int64{1, 2, 3, 5, 6} {
			values = append(values, new(big.Int).Sub(limit, big.NewInt(distance)))
		}
		for _, x := range values {
			for _, y := range values {
				for _, m := range values {
					fixed = append(fixed, fixture{Words: words, X: x.String(), Y: y.String(), M: m.String(), K: inverseMultiplier(m)})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		randomValue := func(words int) *big.Int {
			buf := make([]byte, words*strconv.IntSize/8)
			_, err := rng.Read(buf)
			must(err)
			return new(big.Int).SetBytes(buf)
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				words := 1 + rng.Intn(8)
				x, y, m := randomValue(words), randomValue(words), randomValue(words)
				k := rng.Uint64() & wordMax
				if i%2 == 0 {
					m.SetBit(m, 0, 1)
					k = inverseMultiplier(m)
					if i%4 == 0 {
						x.Mod(x, m)
						y.Mod(y, m)
					}
				}
				rows[i] = fixture{Words: words, X: x.String(), Y: y.String(), M: m.String(), K: k}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_MONTGOMERY", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanMontgomery", "difftest/math/big/montgomery/testdata/montgomery_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
