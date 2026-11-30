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
	Z, X, Y, Want                      string
	Capacity, Length, Nil, M, N, Alias int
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

func window(n int) *big.Int {
	return new(big.Int).Lsh(big.NewInt(1), uint(n*strconv.IntSize))
}

func magnitude(item string) *big.Int {
	parts := strings.Split(item, ":")
	if len(parts) != 6 {
		log.Fatalf("invalid result %q", item)
	}
	n, err := strconv.Atoi(parts[0])
	must(err)
	return new(big.Int).Mod(parse(parts[4]), window(n))
}

func oracle(c input, result string) {
	parts := strings.Split(result, "|")
	x, y, z := parse(c.X), parse(c.Y), parse(c.Z)
	sum := new(big.Int).Add(x, y)
	if magnitude(parts[0]).Cmp(sum) != 0 {
		log.Fatalf("addition mismatch for %+v", c)
	}
	difference := new(big.Int).Sub(x, y)
	if difference.Sign() < 0 {
		if !strings.HasPrefix(parts[1], "panic:underflow:") {
			log.Fatalf("missing underflow for %+v", c)
		}
	} else if magnitude(parts[1]).Cmp(difference) != 0 {
		log.Fatalf("subtraction mismatch for %+v", c)
	}
	capacity := window(c.Length)
	sum.Add(z, x).Mod(sum, capacity)
	if magnitude(parts[2]).Cmp(sum) != 0 {
		log.Fatalf("in-place value mismatch for %+v", c)
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-nat-add-sub-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	const width = strconv.IntSize
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, width, c.Z, c.Capacity, c.Length, c.Nil, c.X, c.M, c.Y, c.N)
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-add-sub", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			oracle(c, got)
			c.Want = got
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d natural add/sub cases\n", label, len(rows))
	}
	makeInput := func(x, y *big.Int, cap, length, nilFlag, alias int) input {
		z := new(big.Int).Sub(window(cap), big.NewInt(1))
		words := func(n *big.Int) int { return (n.BitLen() + width - 1) / width }
		if alias != 0 {
			source := x
			if alias == 2 {
				source = y
			}
			cap = max(cap, words(source), 1)
			z.Sub(window(cap), window(words(source))).Add(z, source)
		}
		return input{Z: z.String(), X: x.String(), Y: y.String(), Capacity: cap, Length: length,
			Nil: nilFlag, M: words(x), N: words(y), Alias: alias}
	}
	var fixed []input
	values := []*big.Int{big.NewInt(0), big.NewInt(1)}
	for _, n := range []int{1, 2, 3, 4} {
		values = append(values, window(n), new(big.Int).Sub(window(n), big.NewInt(1)))
	}
	for _, x := range values {
		for _, y := range values {
			for cap := range 8 {
				for _, length := range []int{0, cap / 2, cap} {
					fixed = append(fixed, makeInput(x, y, cap, length, 0, 0))
					if cap == 0 {
						fixed = append(fixed, makeInput(x, y, cap, length, 1, 0))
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
				x := new(big.Int).Rand(r, window(r.Intn(6)))
				y := new(big.Int).Rand(r, window(r.Intn(6)))
				cap := r.Intn(9)
				rows[i] = makeInput(x, y, cap, r.Intn(cap+1), 0, r.Intn(3))
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_ADD_SUB", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatAddSub", "difftest/math/big/nat-add-sub/testdata/add_sub_test.go"))
}
