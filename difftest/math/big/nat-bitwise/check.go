package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	X, Y, Backing []uint64
	Tag, Length   int
	Nil           bool
	Want          string
}

const maxWord = uint64(^uint(0))

func words(data []uint64) string {
	cells := make([]string, len(data))
	for i, b := range data {
		cells[i] = strconv.FormatUint(b, 10)
	}
	return strings.Join(cells, ",")
}

func combine(x, y []uint64, n int, truth uint64) []uint64 {
	left, right := make([]uint64, n), make([]uint64, n)
	copy(left, x)
	copy(right, y)
	for i, a := range left {
		b := right[i]
		var desired uint64
		for j := range strconv.IntSize {
			bitA, bitB := a>>j&1, b>>j&1
			desired |= (truth >> (2*bitA + bitB) & 1) << j
		}
		left[i] = desired
	}
	return left
}

func oracle(c fixture) string {
	x, y := c.X, c.Y
	if c.Tag >= 3 {
		y = x
	}
	backing, nilSlice := c.Backing, c.Nil
	switch c.Tag {
	case 1, 4:
		backing = append(slices.Clone(x), 91, 92)
		nilSlice = false
	case 2:
		backing = append(slices.Clone(y), 93, 94)
		nilSlice = false
	}
	commit := func(written []uint64) string {
		used := len(written)
		for used > 0 && written[used-1] == 0 {
			used--
		}
		if len(written) <= len(backing) {
			result := append(written, backing[len(written):]...)
			text := words(result)
			return fmt.Sprintf("%d:%t:true:%s:%s", used, nilSlice, text, text)
		}
		capacity := 1
		if len(written) > 1 {
			capacity = len(written) + 4
		}
		result := append(written, make([]uint64, capacity-len(written))...)
		return fmt.Sprintf("%d:false:false:%s:%s", used, words(result), words(backing))
	}
	return strings.Join([]string{
		commit(combine(x, y, min(len(x), len(y)), 0b1000)),
		commit(combine(x, y, len(x), 0b0100)),
		commit(combine(x, y, max(len(x), len(y)), 0b1110)),
		commit(combine(x, y, max(len(x), len(y)), 0b0110))}, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-nat-bitwise-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			must(enc.Encode(c))
			nilBit := 0
			if c.Nil {
				nilBit = 1
			}
			fmt.Fprint(&input, strconv.IntSize, " ", c.Tag, " ", len(c.X), " ", len(c.Y), " ", nilBit, " ", c.Length, " ", len(c.Backing))
			for _, row := range [][]uint64{c.X, c.Y, c.Backing} {
				for _, word := range row {
					fmt.Fprint(&input, " ", word)
				}
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-bitwise", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d nat bitwise rows\n", label, len(rows))
	}
	edges := [][]uint64{nil, {1}, {maxWord}, {maxWord>>1 + 1}, {0, 1}, {0, maxWord}, {1, 2, 3}, {maxWord, 0, 1}}
	var fixed []fixture
	for _, x := range edges {
		for _, y := range edges {
			for tag := range 5 {
				for p, capZ := range []int{0, 0, 1, 2, 3, 4, 7, 24} {
					backing := make([]uint64, capZ)
					for k := range backing {
						backing[k] = 211 + uint64(k)
					}
					fixed = append(fixed, fixture{x, y, backing, tag, capZ / 2, p == 0, ""})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		makeWords := func(n int, normalize bool) []uint64 {
			words := make([]uint64, n)
			for i := range words {
				words[i] = r.Uint64() & maxWord
				if r.Intn(9) == 0 {
					words[i] = 0
				}
			}
			if normalize && n > 0 && words[n-1] == 0 {
				words[n-1] = 1
			}
			return words
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				x, y := makeWords(r.Intn(18), true), makeWords(r.Intn(18), true)
				if i%5 == 0 {
					y = slices.Clone(x)
				}
				capZ := r.Intn(22)
				rows[i] = fixture{x, y, makeWords(capZ, false), r.Intn(5), r.Intn(capZ + 1), capZ == 0 && i%2 == 0, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_BITWISE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatBitwise", "difftest/math/big/nat-bitwise/testdata/bitwise_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
