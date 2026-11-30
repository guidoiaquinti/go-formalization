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
	U, V, Q, R, Want             string
	M, N, QCap, RCap, QNil, RNil int
	Stack                        bool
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

// Restoring division of the exact bitstreams is independent of Go's
// word reciprocal, normalized quotient guesses and recursive splitting.
func divideBits(u, v *big.Int) (q, r *big.Int) {
	q, r = new(big.Int), new(big.Int)
	one := big.NewInt(1)
	for i := u.BitLen() - 1; i >= 0; i-- {
		r.Lsh(r, 1)
		if u.Bit(i) != 0 {
			r.Add(r, one)
		}
		if r.Cmp(v) >= 0 {
			r.Sub(r, v)
			q.SetBit(q, i, 1)
		}
	}
	return q, r
}

func placement(old *big.Int, size, capacity, nilBit int, value *big.Int) string {
	used := limbs(value)
	if size <= capacity {
		preserved := new(big.Int).Rsh(old, uint(size*width))
		preserved.Lsh(preserved, uint(size*width)).Add(preserved, value)
		return fmt.Sprintf("%d:%d:%d:1:%s:%s", used, capacity, nilBit, preserved, preserved)
	}
	newCapacity := 1
	if size > 1 {
		newCapacity = size + 4
	}
	return fmt.Sprintf("%d:%d:0:0:%s:%s", used, newCapacity, value, old)
}

func oracle(c fixture) string {
	u, v := integer(c.U), integer(c.V)
	q, r := divideBits(u, v)
	qSize, rSize := c.M-c.N+1, c.M+1
	large := c.N > 1 && u.Cmp(v) >= 0
	switch {
	case c.N == 1:
		qSize, rSize = c.M, limbs(r)
	case !large:
		qSize, rSize = 0, c.M
	}
	wire := placement(integer(c.Q), qSize, c.QCap, c.QNil, q) + "/" +
		placement(integer(c.R), rSize, c.RCap, c.RNil, r)
	if large {
		return wire + "|" + wire
	}
	return wire + "|-"
}

func main() {
	f, err := os.CreateTemp("", "golean-nat-divide-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		direct := 0
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			if !strings.HasSuffix(c.Want, "|-") {
				direct++
			}
			must(enc.Encode(c))
			fmt.Fprintln(&input, width, c.Q, c.QCap, c.QNil, c.R, c.RCap, c.RNil, c.U, c.M, c.V, c.N)
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-divide", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean got %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d natural division rows, %d direct large\n", label, len(rows), direct)
	}
	power := func(n int) *big.Int { return new(big.Int).Lsh(big.NewInt(1), uint(n*width)) }
	backing := func(capacity int, head, tail int64) string {
		if capacity == 0 {
			return "0"
		}
		return new(big.Int).Add(new(big.Int).Mul(power(capacity-1), big.NewInt(tail)), big.NewInt(head)).String()
	}
	makeRow := func(u, v *big.Int, qCap, rCap, profile int) fixture {
		qNil, rNil := 0, 0
		if qCap == 0 && profile%2 == 0 {
			qNil = 1
		}
		if rCap == 0 && profile%3 != 0 {
			rNil = 1
		}
		return fixture{u.String(), v.String(), backing(qCap, 31, 79), backing(rCap, 37, 83), "",
			limbs(u), limbs(v), qCap, rCap, qNil, rNil, profile%2 == 1}
	}
	var fixed []fixture
	one := big.NewInt(1)
	for _, n := range []int{1, 2, 3, 39, 40, 41, 44} {
		low := new(big.Int).Add(power(n-1), one)
		high := new(big.Int).Sub(power(n), one)
		divisors := []*big.Int{low, high}
		if n == 1 {
			divisors = append(divisors, one)
		}
		for _, v := range divisors {
			wide := new(big.Int).Add(new(big.Int).Lsh(v, uint(width)), big.NewInt(1))
			for _, u := range []*big.Int{new(big.Int), new(big.Int).Sub(v, one), v, new(big.Int).Add(v, one), wide} {
				m := limbs(u)
				for _, qCap := range []int{0, 1, max(m-n+1, 0), m + 2} {
					for _, rCap := range []int{0, 1, m, m + 1, m + 2} {
						fixed = append(fixed, makeRow(u, v, qCap, rCap, len(fixed)))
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
				v := new(big.Int).Rand(r, power(1+r.Intn(4)))
				if i%3 == 0 {
					v.Rsh(v, uint(2*width))
				}
				if v.Sign() == 0 {
					v.SetInt64(1)
				}
				u := new(big.Int).Rand(r, power(r.Intn(7)))
				if i%13 == 0 {
					u.Lsh(v, uint(r.Intn(3*width)))
				}
				// Keep a separate dispatcher mix while guaranteeing at
				// least 50,000 direct calls to the large-division path.
				if i%7 != 0 {
					if limbs(v) < 2 {
						v.SetBit(v, width, 1)
					}
					if u.Cmp(v) < 0 {
						u.Add(u, v)
					}
				}
				rows[i] = makeRow(u, v, r.Intn(9), r.Intn(9), i)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_DIVIDE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatDivide", "difftest/math/big/nat-divide/testdata/divide_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
