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

type row struct {
	Significand string
	Precision   uint
	Exponent    int
	Want        string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func scaled(coefficient *big.Int, base int64, exponent int) *big.Rat {
	baseValue := big.NewInt(base)
	value := new(big.Rat).SetInt(coefficient)
	if exponent < 0 {
		return value.Quo(value, new(big.Rat).SetInt(baseValue.Exp(baseValue, big.NewInt(int64(-exponent)), nil)))
	}
	return value.Mul(value, new(big.Rat).SetInt(baseValue.Exp(baseValue, big.NewInt(int64(exponent)), nil)))
}

func compareInterval(c row, wire string) {
	digits, expText, ok := strings.Cut(wire, ":")
	if !ok {
		log.Fatal(wire)
	}
	if c.Significand == "0" {
		if wire != ":0" {
			log.Fatalf("empty decimal changed: %q", wire)
		}
		return
	}
	m, _ := new(big.Int).SetString(c.Significand, 10)
	scale := c.Exponent - int(c.Precision)
	value := scaled(m, 2, scale)
	half := scaled(big.NewInt(1), 2, scale-1)
	lower := new(big.Rat).Sub(value, half)
	upper := new(big.Rat).Add(value, half)
	inBounds := func(candidate *big.Rat) bool {
		left, right := candidate.Cmp(lower), candidate.Cmp(upper)
		return left > 0 && right < 0 || m.Bit(0) == 0 && left >= 0 && right <= 0
	}
	exponent, err := strconv.Atoi(expText)
	must(err)
	coeff, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		log.Fatal(wire)
	}
	rounded := scaled(coeff, 10, exponent-len(digits))
	if !inBounds(rounded) {
		log.Fatalf("%+v gave %q outside its rounding interval", c, wire)
	}
	// Both nearest candidates on the coarser lattice must fail.
	if len(digits) > 1 {
		step := scaled(big.NewInt(1), 10, exponent-len(digits)+1)
		units := new(big.Rat).Quo(value, step)
		below := new(big.Int).Quo(units.Num(), units.Denom())
		left := new(big.Rat).Mul(new(big.Rat).SetInt(below), step)
		right := new(big.Rat).Add(left, step)
		if inBounds(left) || inBounds(right) {
			log.Fatalf("%+v gave %q although a shorter candidate fits", c, wire)
		}
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-round-shortest-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	compare := func(label string, rows []row) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, c.Significand, c.Precision, c.Exponent)
		}
		for i, got := range check.LeanRows("godiff-math-big-round-shortest", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			compareInterval(c, got)
			c.Want = got
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d shortest-decimal rows\n", label, len(rows))
	}
	var fixed []row
	for bits := uint(1); bits <= 8; bits++ {
		for mantissa := 1 << (bits - 1); mantissa < 1<<bits; mantissa++ {
			for exponent := -18; exponent <= 18; exponent++ {
				fixed = append(fixed, row{fmt.Sprint(mantissa), bits, exponent, ""})
			}
		}
	}
	for _, bits := range []uint{23, 24, 52, 53, 63, 64, 65, 127, 128} {
		for _, offset := range []int64{-2, -1, 0, 1, 2} {
			mantissa := new(big.Int).Lsh(big.NewInt(1), bits-1)
			mantissa.Add(mantissa, big.NewInt(offset))
			for _, exponent := range []int{-1074, -256, -33, 0, 33, 256, 1024} {
				fixed = append(fixed, row{mantissa.String(), uint(mantissa.BitLen()), exponent, ""})
			}
		}
	}
	fixed = append(fixed, row{"0", 0, 0, ""})
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				bits := 1 + r.Intn(192)
				bound := new(big.Int).Lsh(big.NewInt(1), uint(bits))
				m := new(big.Int).Rand(r, bound)
				m.SetBit(m, bits-1, 1)
				rows[i] = row{m.String(), uint(bits), r.Intn(513) - 256, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ROUND_SHORTEST", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanRoundShortest", "difftest/math/big/round-shortest/testdata/shortest_test.go"))
}
