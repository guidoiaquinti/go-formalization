package main

import (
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

type input struct {
	Z, X, Want                                     string
	Capacity, Length, Nil, N, Shift, I, Bit, Alias int
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func parse(text string) *big.Int {
	n, ok := new(big.Int).SetString(text, 10)
	if !ok {
		log.Fatal(text)
	}
	return n
}

func interpret(item string) *big.Int {
	var n, cap, nilSlice, reused int
	var result, old string
	if got, err := fmt.Sscanf(strings.ReplaceAll(item, ":", " "), "%d %d %d %d %s %s",
		&n, &cap, &nilSlice, &reused, &result, &old); got != 6 || err != nil {
		log.Fatalf("invalid result %q", item)
	}
	mask := new(big.Int).Exp(big.NewInt(2), big.NewInt(int64(strconv.IntSize*n)), nil)
	return new(big.Int).Mod(parse(result), mask)
}

func checkMagnitude(c input, result string) {
	wires := strings.Split(result, "|")
	x := parse(c.X)
	power := new(big.Int).Exp(big.NewInt(2), big.NewInt(int64(c.Shift)), nil)
	values := []*big.Int{new(big.Int).Mul(x, power), new(big.Int).Quo(x, power)}
	for i, expected := range values {
		if interpret(wires[i]).Cmp(expected) != 0 {
			log.Fatalf("shift %d magnitude mismatch for %+v", i, c)
		}
	}
	if c.Bit > 1 {
		if wires[2] != "panic:set bit is not 0 or 1" {
			log.Fatalf("invalid bit value %d returned %q", c.Bit, wires[2])
		}
		return
	}
	power.Exp(big.NewInt(2), big.NewInt(int64(c.I)), nil)
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(x, power, remainder)
	wantedQuotient := quotient.Int64()&1 == int64(c.Bit)
	if !wantedQuotient {
		if c.Bit == 0 {
			x.Sub(x, power)
		} else {
			x.Add(x, power)
		}
	}
	if interpret(wires[2]).Cmp(x) != 0 {
		log.Fatalf("bit update magnitude mismatch for %+v", c)
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-nat-shift-grow-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	const width = strconv.IntSize
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, width, c.Z, c.Capacity, c.Length, c.Nil,
				c.X, c.N, c.Shift, c.I, c.Bit, c.Alias)
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-shift-grow", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			checkMagnitude(c, got)
			c.Want = got
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d natural shift/grow cases\n", label, len(rows))
	}
	withBacking := func(x *big.Int, n, cap, length, alias, shift, index, bit int) input {
		z := new(big.Int)
		for i := 0; i < cap; i++ {
			z.Or(z, new(big.Int).Lsh(big.NewInt(int64(19+i)), uint(i*width)))
		}
		if alias != 0 {
			z.Rsh(z, uint(n*width)).Lsh(z, uint(n*width)).Or(z, x)
		}
		nilSlice := 0
		if cap == 0 && bit%2 == 0 {
			nilSlice = 1
		}
		return input{Z: z.String(), X: x.String(), Capacity: cap, Length: length, Nil: nilSlice,
			N: n, Shift: shift, I: index, Bit: bit, Alias: alias}
	}
	var fixed []input
	for n := range 5 {
		x := new(big.Int)
		if n != 0 {
			x.Lsh(big.NewInt(1), uint(n*width-1))
		}
		for cap := range 8 {
			for alias := range 2 {
				if alias != 0 && cap < max(1, n) {
					continue
				}
				for _, shift := range []int{0, 1, width - 1, width, width + 1, 3 * width} {
					for bit := range 3 {
						for _, length := range []int{0, min(n, cap), cap} {
							fixed = append(fixed, withBacking(x, n, cap, length, alias, shift, shift, bit))
						}
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]input, 5000)
			for i := range rows {
				n, cap, alias := r.Intn(5), r.Intn(9), r.Intn(2)
				if alias != 0 {
					cap = max(cap, n, 1)
				}
				x := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(n*width)))
				if n > 0 {
					x.SetBit(x, (n-1)*width+r.Intn(width), 1)
				}
				rows[i] = withBacking(x, n, cap, r.Intn(cap+1), alias, r.Intn(3*width+1), r.Intn(5*width+1), r.Intn(3))
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_SHIFT_GROW", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatShiftGrow", "difftest/math/big/nat-shift-grow/testdata/shift_test.go"))
}
