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
	U, V, Want string
	M, N       int
	Pair       [4]uint64
}

const width = strconv.IntSize
const wordMask = uint64(^uint(0))

func restore(u, v *big.Int) (*big.Int, *big.Int) {
	q, r := new(big.Int), new(big.Int)
	for bit := u.BitLen() - 1; bit >= 0; bit-- {
		r.Lsh(r, 1)
		r.SetBit(r, 0, u.Bit(bit))
		if r.Cmp(v) >= 0 {
			r.Sub(r, v)
			q.SetBit(q, bit, 1)
		}
	}
	return q, r
}

func comparePair(p [4]uint64) bool {
	pack := func(hi, lo uint64) *big.Int {
		value := new(big.Int).Lsh(new(big.Int).SetUint64(hi), width)
		return value.Add(value, new(big.Int).SetUint64(lo))
	}
	return pack(p[0], p[1]).Cmp(pack(p[2], p[3])) > 0
}

func integer(text string) *big.Int {
	n, ok := new(big.Int).SetString(text, 10)
	if !ok {
		log.Fatalf("invalid fixture %q", text)
	}
	return n
}

func main() {
	f, err := os.CreateTemp("", "golean-nat-div-internal-*")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			q, r := restore(integer(c.U), integer(c.V))
			pair := q.String() + ":" + r.String()
			c.Want = fmt.Sprintf("%s|%s|%t", pair, pair, comparePair(c.Pair))
			must(enc.Encode(c))
			fmt.Fprintln(&input, width, c.M, c.N, c.U, c.V, c.Pair[0], c.Pair[1], c.Pair[2], c.Pair[3])
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-div-internal", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d natural division work rows\n", label, len(rows))
	}
	one := big.NewInt(1)
	forced := func(n int) *big.Int { return new(big.Int).Lsh(big.NewInt(1), uint(width*n-1)) }
	edges := []uint64{0, 1, wordMask / 2, wordMask/2 + 1, wordMask}
	var fixed []fixture
	for _, n := range []int{2, 3, 39, 40, 41, 46, 80} {
		edge := forced(n)
		for _, v := range []*big.Int{new(big.Int).Add(edge, one), new(big.Int).Sub(new(big.Int).Lsh(edge, 1), one)} {
			for _, u := range []*big.Int{new(big.Int), new(big.Int).Sub(v, one), v, new(big.Int).Add(v, one), new(big.Int).Lsh(v, uint(width*n))} {
				for extra := range 3 {
					m := max(n, (u.BitLen()+width-1)/width) + extra
					for i, x := range edges {
						y := edges[(i+extra)%len(edges)]
						fixed = append(fixed, fixture{u.String(), v.String(), "", m, n, [4]uint64{x, y, y, x}})
					}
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
				n := 2 + r.Intn(6)
				m := n + r.Intn(6)
				v := new(big.Int).Rand(r, forced(n))
				v.SetBit(v, width*n-1, 1)
				u := new(big.Int).Rand(r, forced(m))
				if i%5 == 0 {
					u.SetBit(u, m*width-1, 1)
				}
				pair := [4]uint64{r.Uint64() & wordMask, r.Uint64() & wordMask, r.Uint64() & wordMask, r.Uint64() & wordMask}
				if i%3 == 0 {
					pair[2] = pair[0]
				}
				if i%7 == 0 {
					pair[3] = pair[1]
				}
				rows[i] = fixture{u.String(), v.String(), "", m, n, pair}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_DIV_INTERNAL", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatDivInternal", "difftest/math/big/nat-div-internal/testdata/divide_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
