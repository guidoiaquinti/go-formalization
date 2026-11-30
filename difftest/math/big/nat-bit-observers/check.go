package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct {
	Words [4]uint64
	N, I  int
	Want  string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func oracle(c input) string {
	const width = strconv.IntSize
	leading := width
	for i := 0; i < width; i++ {
		if c.Words[0]>>i&1 != 0 {
			leading = width - i - 1
		}
	}
	length, first, ones, bit, sticky := 0, 0, 0, 0, 0
	for i := 0; i < width*c.N; i++ {
		if c.Words[i/width]>>(i%width)&1 == 0 {
			continue
		}
		length = i + 1
		if ones == 0 {
			first = i
		}
		ones++
		if i == c.I {
			bit = 1
		}
		if i < c.I {
			sticky = 1
		}
	}
	exp, power := 0, 0
	if ones == 1 {
		exp, power = first, 1
	}
	return fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d", leading, length, first, exp, power, bit, sticky)
}

func main() {
	f, err := os.CreateTemp("", "golean-nat-bit-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	const width = strconv.IntSize
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, width, c.I, c.N, c.Words[0], c.Words[1], c.Words[2], c.Words[3])
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-bit-observers", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			c.Want = oracle(c)
			if got != c.Want {
				log.Fatalf("%s %+v: Lean %q", label, c, got)
			}
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d native bit observation cases\n", label, len(rows))
	}
	var fixed []input
	for i := 0; i < 4*width; i++ {
		for _, query := range []int{0, max(0, i-1), i, i + 1, 4 * width, 4*width + 1} {
			power := input{N: 1 + i/width, I: query}
			power.Words[i/width] = 1 << (i % width)
			fixed = append(fixed, power)
			if i != 0 {
				power.Words[0] |= 1
				fixed = append(fixed, power)
			}
		}
	}
	fixed = append(fixed, input{}, input{I: 4*width + 1})
	compare("fixed", fixed)
	mask := uint64(^uint(0))
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]input, 5000)
			for i := range rows {
				c := input{N: 1 + r.Intn(4), I: r.Intn(4*width + 2)}
				for j := 0; j < c.N; j++ {
					c.Words[j] = r.Uint64() & mask
				}
				c.Words[c.N-1] |= 1 << r.Intn(width)
				if i%5 == 0 {
					clear(c.Words[:c.N-1])
				}
				rows[i] = c
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_BIT_OBSERVERS", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatBitObservers", "difftest/math/big/nat-bit-observers/testdata/observers_test.go"))
}
