package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Z, X, Y, Want       string
	M, N, Cap, Nil, Tag int
	Stack               bool
}

const width = strconv.IntSize

func integer(text string) *big.Int {
	n, ok := new(big.Int).SetString(text, 10)
	if !ok {
		log.Fatalf("invalid fixture %q", text)
	}
	return n
}
func limbs(n *big.Int) int { return (n.BitLen() + width - 1) / width }

func unsignedProduct(x, y *big.Int) *big.Int {
	acc := new(big.Int)
	term := new(big.Int).Abs(x)
	magnitude := new(big.Int).Abs(y)
	for i := range magnitude.BitLen() {
		if magnitude.Bit(i) != 0 {
			acc.Add(acc, term)
		}
		term.Lsh(term, 1)
	}
	return acc
}

func expect(c fixture) (string, string) {
	x, y := integer(c.X), integer(c.Y)
	if c.Tag >= 3 {
		y = x
	}
	p := unsignedProduct(x, y)
	sign := p.Sign() != 0 && (x.Sign() < 0) != (y.Sign() < 0)
	request := 0
	switch {
	case p.Sign() == 0:
	case c.Tag >= 3:
		request = 2 * c.M
	default:
		request = c.M + c.N
	}
	aliased := c.Tag == 1 || c.Tag == 2 || c.Tag == 4
	detach := aliased && (c.Tag == 4 && c.M > 1 || c.Tag < 3 && min(c.M, c.N) > 1)
	if request == 0 {
		detach = false
	}
	old := integer(c.Z)
	oldAtCall := old.String()
	size, nilSlice := c.Cap, c.Nil != 0
	backing := p.String()
	reuse := !detach && request <= size
	if reuse {
		shift := uint(request * width)
		high := new(big.Int).Rsh(old, shift)
		high.Lsh(high, shift).Add(high, p)
		backing = high.String()
		oldAtCall = backing
	} else {
		nilSlice = false
		size = request + 4
	}
	product := fmt.Sprintf("%t:%d:%d:%t:%t:%s:%s", sign, limbs(p), size, nilSlice, reuse, backing, oldAtCall)
	magnitude := new(big.Int).Abs(x)
	lo32 := new(big.Int).And(magnitude, new(big.Int).SetUint64(math.MaxUint32))
	lo64 := new(big.Int).And(magnitude, new(big.Int).SetUint64(math.MaxUint64))
	low := lo32.String() + ":" + lo64.String()
	return product + "|" + low, low
}

func main() {
	f, err := os.CreateTemp("", "golean-int-mul-low-*")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		wants := make([]string, len(rows))
		for i := range rows {
			c := &rows[i]
			native, low := expect(*c)
			c.Want = native
			wants[i] = native + "|" + low
			must(enc.Encode(*c))
			fmt.Fprintln(&input, width, c.Z, c.Cap, c.Nil, c.X, c.M, c.Y, c.N, c.Tag)
		}
		for i, got := range check.LeanRows("godiff-math-big-int-mul-low", len(rows), strings.NewReader(input.String())) {
			if got != wants[i] {
				log.Fatalf("%s row %+v: Lean gave %q want %q", label, rows[i], got, wants[i])
			}
		}
		fmt.Printf("%s: %d signed integer products and low-word cases\n", label, len(rows))
	}
	bound := func(n int) *big.Int { return new(big.Int).Lsh(big.NewInt(1), uint(n*width)) }
	makeRow := func(x, y *big.Int, tag, cap, profile int) fixture {
		m, n := limbs(x), limbs(y)
		source := new(big.Int)
		keep := 0
		switch tag {
		case 1, 4:
			source.Abs(x)
			keep = m
		case 2:
			source.Abs(y)
			keep = n
		}
		if tag == 1 || tag == 2 || tag == 4 {
			cap = max(cap, keep, 1)
		}
		if cap > keep {
			tail := new(big.Int).Mul(bound(cap-1), big.NewInt(79))
			source.Add(source, tail)
		}
		nilBit := 0
		if cap == 0 && profile%2 == 0 {
			nilBit = 1
		}
		return fixture{source.String(), x.String(), y.String(), "", m, n, cap, nilBit, tag, profile%2 == 1}
	}
	var fixed []fixture
	edges := []string{"0", "1", "-1", "4294967295", "4294967296", "-9223372036854775808",
		"18446744073709551615", "18446744073709551616", "-18446744073709551617", "5192296858534827628530496329220095"}
	for _, x := range edges {
		for _, y := range edges {
			for tag := range 5 {
				for _, cap := range []int{0, 1, 5} {
					fixed = append(fixed, makeRow(integer(x), integer(y), tag, cap, len(fixed)))
				}
			}
		}
	}
	for _, n := range []int{11, 12, 39, 40, 79, 80, 81} {
		wide := new(big.Int).Sub(bound(n), big.NewInt(1))
		negative := new(big.Int).Neg(wide)
		for tag := range 5 {
			fixed = append(fixed, makeRow(negative, wide, tag, 2*n, len(fixed)))
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		random := func() *big.Int {
			v := new(big.Int).Rand(r, bound(r.Intn(7)))
			if r.Intn(2) == 0 {
				v.Neg(v)
			}
			return v
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				x, y := random(), random()
				rows[i] = makeRow(x, y, r.Intn(5), r.Intn(12), i)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_INT_MUL_LOW", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntMulLow", "difftest/math/big/int-mul-low/testdata/mul_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
