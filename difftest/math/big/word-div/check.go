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
	Z, X, Want              string
	Cap, Len, Nil, M, Alias int
	D, Hi, Lo               uint64
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func parse(s string) *big.Int {
	x, ok := new(big.Int).SetString(s, 10)
	if !ok {
		log.Fatal(s)
	}
	return x
}

func power(bits int) *big.Int { return new(big.Int).Lsh(big.NewInt(1), uint(bits)) }

func slowDivision(x, d *big.Int) (*big.Int, *big.Int) {
	q, r := new(big.Int), new(big.Int)
	for i := x.BitLen() - 1; i >= 0; i-- {
		r.Lsh(r, 1)
		r.SetBit(r, 0, x.Bit(i))
		if r.Cmp(d) >= 0 {
			r.Sub(r, d)
			q.SetBit(q, i, 1)
		}
	}
	return q, r
}

func reference(c input, wire string) {
	if c.D == 0 {
		if wire != "panic:division by zero" {
			log.Fatalf("zero divisor: got %q", wire)
		}
		return
	}
	width := strconv.IntSize
	parts := strings.Split(wire, "|")
	qFields := strings.Split(parts[0], ":")
	length, err := strconv.Atoi(qFields[0])
	must(err)
	got := new(big.Int).Mod(parse(qFields[4]), power(width*length))
	x, divisor := parse(c.X), new(big.Int).SetUint64(c.D)
	q, r := slowDivision(x, divisor)
	if q.Cmp(got) != 0 || qFields[6] != r.String() || parts[1] != r.String() {
		log.Fatalf("natural word division for %+v: %q", c, wire)
	}
	withHigh := func(bits int, low *big.Int) string {
		n := new(big.Int).Lsh(new(big.Int).SetUint64(c.Hi), uint(bits))
		n.Add(n, low)
		q, r := slowDivision(n, divisor)
		return q.String() + ":" + r.String()
	}
	norm := new(big.Int).Lsh(new(big.Int).Set(divisor), uint(width-divisor.BitLen()))
	rec, _ := slowDivision(new(big.Int).Sub(power(2*width), big.NewInt(1)), norm)
	rec.Sub(rec, power(width))
	if parts[2] != withHigh(width*c.M, x) || parts[3] != withHigh(width, new(big.Int).SetUint64(c.Lo)) ||
		parts[4] != rec.String() {
		log.Fatalf("vector or reciprocal division for %+v: %q", c, wire)
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-word-div-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	const width = strconv.IntSize
	mask := uint64(^uint(0))
	compare := func(label string, rows []input) {
		var text strings.Builder
		for _, c := range rows {
			fmt.Fprintln(&text, width, c.Z, c.Cap, c.Len, c.Nil, c.X, c.M, c.D, c.Hi, c.Lo)
		}
		for i, got := range check.LeanRows("godiff-math-big-word-div", len(rows), strings.NewReader(text.String())) {
			c := rows[i]
			reference(c, got)
			c.Want = got
			must(encoder.Encode(c))
		}
		fmt.Printf("%s: %d word division cases\n", label, len(rows))
	}
	makeInput := func(x *big.Int, cap, length, aliased int, d, hi, lo uint64) input {
		m := (x.BitLen() + width - 1) / width
		z := new(big.Int).Sub(power(width*cap), big.NewInt(1))
		if aliased != 0 {
			cap = max(cap, m, 1)
			z.Sub(power(width*cap), power(width*m)).Add(z, x)
		}
		nilFlag := 0
		if cap == 0 && lo&1 != 0 {
			nilFlag = 1
		}
		if d != 0 {
			hi %= d
		}
		return input{Z: z.String(), X: x.String(), Cap: cap, Len: length, Nil: nilFlag, M: m,
			Alias: aliased, D: d, Hi: hi, Lo: lo}
	}
	var fixed []input
	for n := range 6 {
		x := new(big.Int).Sub(power(width*n), big.NewInt(1))
		for _, d := range []uint64{0, 1, 2, 3, 7, mask / 2, mask/2 + 1, mask - 1, mask} {
			for _, lo := range []uint64{0, 1, mask / 2, mask} {
				for alias := range 2 {
					for _, cap := range []int{0, n + 1} {
						fixed = append(fixed, makeInput(x, cap, 0, alias, d, d-1, lo))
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
				n, cap := r.Intn(6), r.Intn(8)
				x := new(big.Int).Rand(r, power(width*n))
				d := max(r.Uint64()&mask, 1)
				if i%7 == 0 {
					d = 1 + uint64(r.Intn(31))
				}
				rows[i] = makeInput(x, cap, r.Intn(cap+1), r.Intn(2), d, r.Uint64()&mask, r.Uint64()&mask)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_WORD_DIV", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanWordDiv", "difftest/math/big/word-div/testdata/div_test.go"))
}
