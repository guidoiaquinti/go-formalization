package main

import (
	"encoding/gob"
	"encoding/hex"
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
	X, Z, Want                                                  string
	N, Cap, Len, Nil, Negative, FactorNegative, Alias, Exponent int
	Factor, Base, PowBase                                       uint64
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func parse(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		log.Fatal(s)
	}
	return n
}
func bound(bits int) *big.Int { return new(big.Int).Lsh(big.NewInt(1), uint(bits)) }
func oracle(c input, result string) {
	parts := strings.Split(result, "|")
	width := strconv.IntSize
	word := bound(width)
	b := new(big.Int).SetUint64(c.Base)
	v := new(big.Int).Set(b)
	next := new(big.Int).Mul(v, b)
	n := 1
	for next.Cmp(word) < 0 {
		v.Set(next)
		next.Mul(next, b)
		n++
	}
	p := new(big.Int).Exp(new(big.Int).SetUint64(c.PowBase), big.NewInt(int64(max(0, c.Exponent))), word)
	fields := strings.Split(parts[2], ":")
	length, err := strconv.Atoi(fields[0])
	must(err)
	x := parse(c.X)
	visible := new(big.Int).Mod(parse(fields[4]), bound(width*length))
	scaled := new(big.Int).Mul(x, new(big.Int).SetUint64(c.Factor))
	sign := strconv.Itoa(c.Negative ^ c.FactorNegative)
	raw := strings.TrimLeft(hex.EncodeToString(x.Bytes()), "0")
	if raw == "" {
		raw = "0"
	}
	if parts[0] != fmt.Sprintf("%s:%d", v, n) || parts[1] != p.String() || visible.Cmp(scaled) != 0 ||
		fields[6] != sign || parts[3] != "0x"+raw {
		log.Fatalf("scalar oracle mismatch for %+v: %q", c, result)
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-nat-scalar-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	const width = strconv.IntSize
	mask := uint64(^uint(0))
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, width, c.X, c.N, c.Z, c.Cap, c.Len, c.Nil, c.Negative, c.FactorNegative, c.Factor, c.Base, c.PowBase, c.Exponent)
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-scalar", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			oracle(c, got)
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d natural scalar rows\n", label, len(rows))
	}
	makeRow := func(x *big.Int, cap, length, neg, fneg, alias, exp int, factor, base, pbase uint64) input {
		n := (x.BitLen() + width - 1) / width
		z := new(big.Int).Sub(bound(width*cap), big.NewInt(1))
		if alias != 0 {
			cap = max(cap, n, 1)
			z.Sub(bound(width*cap), bound(width*n)).Add(z, x)
		}
		nilFlag := 0
		if cap == 0 && neg == 0 {
			nilFlag = 1
		}
		return input{X: x.String(), Z: z.String(), N: n, Cap: cap, Len: length, Nil: nilFlag, Negative: neg,
			FactorNegative: fneg, Alias: alias, Exponent: exp, Factor: factor, Base: base, PowBase: pbase}
	}
	var fixed []input
	for _, base := range []uint64{2, 3, 10, 16, 36, 62, mask / 2, mask} {
		for _, bits := range []int{0, 1, width - 1, width, width + 1, 2 * width, 3 * width} {
			x := new(big.Int).Sub(bound(bits), big.NewInt(1))
			for _, factor := range []uint64{0, 1, 2, mask} {
				for i, exp := range []int{-3, 0, 1, 2, 31, 63, 64, 127} {
					for alias := range 2 {
						pbase := base
						if i%4 < 2 {
							pbase = uint64(i % 4)
						}
						fixed = append(fixed, makeRow(x, i%4, 0, i%2, (i/2)%2, alias, exp, factor, base, pbase))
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
				x := new(big.Int).Rand(r, bound(r.Intn(257)))
				cap := r.Intn(8)
				base := max(2, r.Uint64()&mask)
				if i%2 == 0 {
					base = 2 + uint64(r.Intn(61))
				}
				factor := r.Uint64() & mask
				if i%17 == 0 {
					factor = 0
				}
				rows[i] = makeRow(x, cap, r.Intn(cap+1), r.Intn(2), r.Intn(2), r.Intn(2), r.Intn(140)-8,
					factor, base, r.Uint64()&mask)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_SCALAR", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatScalar", "difftest/math/big/nat-scalar/testdata/scalar_test.go"))
}
