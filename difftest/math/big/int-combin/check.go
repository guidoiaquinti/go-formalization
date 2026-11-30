package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	A, B, N, K   int64
	U, V         uint64
	Radicand     string
	Alias, Stack bool
	Want         string
}

func signedRange(a, b int64) *big.Int {
	product := big.NewInt(1)
	if a > b {
		return product
	}
	if a <= 0 && b >= 0 {
		return big.NewInt(0)
	}
	for i := a; ; i++ {
		product.Mul(product, big.NewInt(i))
		if i == b {
			return product
		}
	}
}

func naturalRange(a, b uint64) *big.Int {
	product := big.NewInt(1)
	if a == 0 {
		return big.NewInt(0)
	}
	for i := a; i <= b; i++ {
		product.Mul(product, new(big.Int).SetUint64(i))
		if i == b {
			break
		}
	}
	return product
}

func choose(n, k int64) *big.Int {
	if k < 0 || n < k {
		return big.NewInt(0)
	}
	k = min(k, n-k)
	if k == 0 {
		return big.NewInt(1)
	}
	numerator := signedRange(n-k+1, n)
	return numerator.Quo(numerator, signedRange(1, k))
}

func root(x *big.Int) string {
	result := new(big.Int)
	for i := (x.BitLen()+1)/2 - 1; i >= 0; i-- {
		result.SetBit(result, i, 1)
		if new(big.Int).Mul(result, result).Cmp(x) > 0 {
			result.SetBit(result, i, 0)
		}
	}
	return result.String()
}

func oracle(c fixture) string {
	x, ok := new(big.Int).SetString(c.Radicand, 10)
	if !ok {
		log.Fatal("invalid fixture radicand")
	}
	r, s := "square root of negative number", "-"
	if x.Sign() >= 0 {
		r = root(x)
		s = r
	}
	return fmt.Sprintf("%s|%s|%s|%s|%s", signedRange(c.A, c.B), naturalRange(c.U, c.V), choose(c.N, c.K), r, s)
}

func main() {
	f, err := os.CreateTemp("", "golean-int-combin-*.gob")
	must(err)
	defer os.Remove(f.Name())
	buf := bufio.NewWriter(f)
	enc := gob.NewEncoder(buf)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			fmt.Fprintln(&input, c.A, c.B, c.U, c.V, c.N, c.K, c.Radicand)
			c.Want = oracle(*c)
			must(enc.Encode(*c))
		}
		for i, got := range check.LeanRows("godiff-math-big-int-combin", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v yielded %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d exact integer arithmetic rows\n", label, len(rows))
	}
	ranges := [...][2]int64{{7, 3}, {-7, -5}, {-1, -1}, {-11, -4}, {-3, 2}, {0, 0}, {0, 9}, {1, 12}, {math.MinInt64, math.MinInt64 + 4}, {math.MaxInt64 - 4, math.MaxInt64}, {math.MinInt64, math.MaxInt64}}
	unSigned := [...][2]uint64{{0, math.MaxUint64}, {0, 0}, {2, 1}, {1, 1}, {6, 7}, {2, 12}, {math.MaxUint64, math.MaxUint64}, {math.MaxUint64 - 3, math.MaxUint64}}
	binomial := [...][2]int64{{-1, 0}, {-1, -1}, {4, -1}, {4, 5}, {0, 0}, {18, 7}, {18, 11}, {math.MaxInt64, 0}, {math.MaxInt64, 1}, {math.MaxInt64, 2}, {math.MaxInt64, math.MaxInt64 - 2}, {math.MaxInt64, math.MaxInt64}}
	radicals := []string{"-1", "0", "1", "2", "3", "4", "8", "9", "15", "16", "17", "18446744073709551615"}
	var fixed []fixture
	for i, ab := range ranges {
		for j, uv := range unSigned {
			for l, nk := range binomial {
				for alias := range 2 {
					fixed = append(fixed, fixture{ab[0], ab[1], nk[0], nk[1], uv[0], uv[1], radicals[(i+j+l)%len(radicals)], alias == 1, l%2 == 1, ""})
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
				delta := int64(r.Intn(27) - 4)
				a := int64(r.Uint64())
				if delta > 0 {
					a = min(a, math.MaxInt64-delta)
				} else {
					a = max(a, math.MinInt64-delta)
				}
				u := min(r.Uint64(), math.MaxUint64-uint64(max(0, delta)))
				var v uint64
				if delta < 0 {
					u = max(u, uint64(-delta))
					v = u - uint64(-delta)
				} else {
					v = u + uint64(delta)
				}
				n, k := int64(r.Intn(170)-8), int64(r.Intn(175)-9)
				b := make([]byte, r.Intn(33))
				_, err := r.Read(b)
				must(err)
				x := new(big.Int).SetBytes(b)
				switch i % 9 {
				case 0:
					x.Neg(x)
				case 1, 2, 3:
					x.Rsh(x, uint(x.BitLen()/2))
					x.Mul(x, x).Add(x, big.NewInt(int64(i%9)-2))
				}
				rows[i] = fixture{a, a + delta, n, k, u, v, x.String(), i%2 == 0, i%3 == 0, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_INT_COMBIN", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntCombin", "difftest/math/big/int-combin/testdata/combin_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
