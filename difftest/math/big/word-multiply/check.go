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
	M, A uint64
	X, Y []uint64
	Tag  int
	Want string
}

const width = strconv.IntSize
const maxWord = uint64(^uint(0))

func value(words []uint64) *big.Int {
	n := new(big.Int)
	limb := new(big.Int)
	for i := len(words) - 1; i >= 0; i-- {
		n.Lsh(n, width)
		n.Add(n, limb.SetUint64(words[i]))
	}
	return n
}

func product(n *big.Int, m uint64) *big.Int {
	total := new(big.Int)
	column := new(big.Int).Set(n)
	for m != 0 {
		if m&1 != 0 {
			total.Add(total, column)
		}
		column.Lsh(column, 1)
		m >>= 1
	}
	return total
}

func vector(n *big.Int, length int) string {
	n = new(big.Int).Set(n)
	limbs := make([]string, length)
	limb, mask := new(big.Int), new(big.Int).SetUint64(maxWord)
	for i := range limbs {
		limbs[i] = strconv.FormatUint(limb.And(n, mask).Uint64(), 10)
		n.Rsh(n, width)
	}
	return n.String() + ":" + strings.Join(limbs, ",")
}

func scalar(n *big.Int) string {
	low := new(big.Int).And(n, new(big.Int).SetUint64(maxWord)).Uint64()
	return fmt.Sprintf("%s:%d", new(big.Int).Rsh(n, width), low)
}

func oracle(c fixture) string {
	x, y := value(c.X), value(c.Y)
	if c.Tag >= 3 {
		y = x
	}
	seed := new(big.Int).SetUint64(c.A)
	mulA := product(new(big.Int).SetUint64(c.M), c.A)
	first := scalar(mulA)
	carry := [5]uint64{0, 1, maxWord, c.M, c.A}[c.Tag]
	second := scalar(mulA.Add(mulA, new(big.Int).SetUint64(carry)))
	xm := product(x, c.M)
	xm.Add(xm, seed)
	ym := product(y, c.M)
	inplace := vector(ym.Add(ym, x), len(c.X))
	ym.Add(ym, seed)
	xmWire, ymWire := vector(xm, len(c.X)), vector(ym, len(c.X))
	return strings.Join([]string{first, second, xmWire, xmWire, ymWire, ymWire, inplace}, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-word-multiply-*")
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
			fmt.Fprint(&input, width, " ", c.M, " ", c.A, " ", c.Tag)
			for j, x := range c.X {
				fmt.Fprint(&input, " ", x, " ", c.Y[j])
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-math-big-word-multiply", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d word multiply rows\n", label, len(rows))
	}
	edges := []uint64{0, 1, 2, maxWord >> 1, maxWord>>1 + 1, maxWord - 1, maxWord}
	var fixed []fixture
	for k, m := range edges {
		for l, a := range edges {
			for _, length := range []int{0, 1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 31, 32, 33} {
				for tag := range 5 {
					x, y := make([]uint64, length), make([]uint64, length)
					for i := range x {
						x[i] = edges[(k+(i%3))%len(edges)]
						y[i] = edges[(l+2*(i%3))%len(edges)]
					}
					fixed = append(fixed, fixture{m, a, x, y, tag, ""})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := r.Intn(34)
				x, y := make([]uint64, n), make([]uint64, n)
				for j := range x {
					x[j], y[j] = r.Uint64()&maxWord, r.Uint64()&maxWord
				}
				rows[i] = fixture{r.Uint64() & maxWord, r.Uint64() & maxWord, x, y, r.Intn(5), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_WORD_MULTIPLY", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanWordMultiply", "difftest/math/big/word-multiply/testdata/multiply_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
