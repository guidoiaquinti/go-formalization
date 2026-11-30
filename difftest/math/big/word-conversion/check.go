package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/bits"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Base, Leaf, Words, OutSize int
	Value, Want                string
}

func row(value *big.Int, base, leaf, pad int, short bool) fixture {
	n := value.BitLen()
	floorLog := bits.Len(uint(base)) - 1
	length := (n+floorLog-1)/floorLog + pad
	if short && leaf == 0 {
		length = pad
	}
	return fixture{Base: base, Leaf: leaf, Words: (n + strconv.IntSize - 1) / strconv.IntSize, OutSize: length, Value: value.String()}
}

func main() {
	file, err := os.CreateTemp("", "golean-word-conversion-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&input, strconv.IntSize, c.Base, c.Leaf, c.Words, c.Value, c.OutSize)
		}
		for i, got := range check.LeanRows("godiff-math-big-word-conversion", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d word conversion rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, base := range []int{2, 3, 8, 10, 16, 36, 37, 62} {
		for _, leaf := range []int{0, 2, 8} {
			for _, n := range []int{0, 1, 2, 3, 7, 8, 9, 10, 16, 17, 33} {
				value := big.NewInt(0)
				if n > 0 {
					value.Lsh(big.NewInt(1), uint(n*strconv.IntSize-1))
					value.Add(value, big.NewInt(29))
				}
				for _, pad := range []int{0, 1, 3} {
					fixed = append(fixed, row(value, base, leaf, pad, true))
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				data := make([]byte, rng.Intn(13*strconv.IntSize/8+1))
				_, _ = rng.Read(data)
				leaf := []int{0, 2, 8}[rng.Intn(3)]
				rows[i] = row(new(big.Int).SetBytes(data), 2+rng.Intn(61), leaf, rng.Intn(5), i%3 == 0)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_WORD_CONVERSION", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanWordConversion", "difftest/math/big/word-conversion/testdata/conversion_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
