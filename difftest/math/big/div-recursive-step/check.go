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
	U, V, Z, Want         string
	UWords, QWords, Depth int
}

func main() {
	file, err := os.CreateTemp("", "golean-div-recursive-step-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprintln(&input, strconv.IntSize, 40, row.QWords, row.U, row.V, row.Z)
		}
		for i, got := range check.LeanRows("godiff-math-big-div-recursive-step", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d recursive division step rows\n", label, len(rows))
	}

	word := func(words int) *big.Int {
		return new(big.Int).Lsh(big.NewInt(1), uint(words*strconv.IntSize))
	}
	wordLength := func(n *big.Int) int { return (n.BitLen() + strconv.IntSize - 1) / strconv.IntSize }
	fixtureFor := func(u, v *big.Int, padding, spare, depth, dirty int) fixture {
		qWords := max(1, wordLength(u)-wordLength(v)+1) + spare
		var z big.Int
		switch dirty {
		case 1:
			z.SetInt64(17)
		case 2:
			z.Sub(word(qWords), big.NewInt(1))
		}
		return fixture{U: u.String(), V: v.String(), Z: z.String(), UWords: wordLength(u) + padding, QWords: qWords, Depth: depth}
	}
	var fixed []fixture
	for _, words := range []int{2, 3, 17, 38, 39, 40, 41, 42, 63, 79, 80, 81} {
		for _, v := range []*big.Int{new(big.Int).Rsh(word(words), 1), new(big.Int).Sub(word(words), big.NewInt(1))} {
			for _, u := range []*big.Int{new(big.Int), big.NewInt(1), new(big.Int).Sub(v, big.NewInt(1)), new(big.Int).Set(v), new(big.Int).Add(v, big.NewInt(1)),
				new(big.Int).Sub(word(words+1), big.NewInt(1)), new(big.Int).Sub(word(2*words+3), big.NewInt(1))} {
				for dirty := range 3 {
					for _, padding := range []int{0, 2} {
						for _, spare := range []int{0, 2} {
							fixed = append(fixed, fixtureFor(u, v, padding, spare, 1, dirty))
						}
					}
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		natural := func(words int) *big.Int {
			raw := make([]byte, words*strconv.IntSize/8)
			_, err := rng.Read(raw)
			must(err)
			return new(big.Int).SetBytes(raw)
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				words := 2 + rng.Intn(50)
				v := natural(words)
				v.SetBit(v, words*strconv.IntSize-1, 1)
				uWords := max(0, words+rng.Intn(12)-5)
				if i%9 == 0 {
					uWords += words
				}
				u := natural(uWords)
				rows[i] = fixtureFor(u, v, rng.Intn(3), rng.Intn(3), rng.Intn(4), rng.Intn(3))
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_DIV_RECURSIVE_STEP", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanDivRecursiveStep", "difftest/math/big/div-recursive-step/testdata/div_step_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
