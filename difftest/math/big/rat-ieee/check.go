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
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N, D string
	Bits uint64
	Want string
}

func parse(text string) *big.Int {
	n, ok := new(big.Int).SetString(text, 10)
	if !ok {
		log.Fatal(text)
	}
	return n
}

func oracle(c fixture) string {
	value := new(big.Rat).SetFrac(parse(c.N), parse(c.D))
	// Source fixtures have at most 1,600 bits in either fraction component.
	// 4,096 bits preserves the correct side of every binary midpoint here.
	widened := new(big.Float).SetPrec(4096).SetRat(value)
	f32, _ := widened.Float32()
	f64, _ := widened.Float64()
	exact := func(f float64, fractionBits int, minPower int) bool {
		if math.IsInf(f, 0) {
			return false
		}
		if new(big.Rat).SetFloat64(f).Cmp(value) == 0 {
			return true
		}
		if f != 0 {
			return false
		}
		// The pinned routine can retain its pre-underflow exactness flag
		// when the quotient fits exactly before the final scale to zero.
		expectStickyFree := value.Num().BitLen() <= fractionBits+1 &&
			value.Denom().BitLen() == int(value.Denom().TrailingZeroBits())+1
		belowHalf := value.Num().BitLen()-value.Denom().BitLen() < minPower-1
		return expectStickyFree && belowHalf
	}
	e32, e64 := exact(float64(f32), 23, -149), exact(f64, 52, -1074)
	b32, b64 := math.Float32bits(f32), math.Float64bits(f64)
	f := math.Float64frombits(c.Bits)
	next, success := value, false
	if !math.IsInf(f, 0) && !math.IsNaN(f) {
		next, _ = new(big.Float).SetFloat64(f).Rat(nil)
		success = true
	}
	return fmt.Sprintf("%d:%t|%d:%t|%d:%t|%d:%t|%t:%s",
		b32, e32, b64, e64, b32&0x7fffffff, e32, b64&0x7fffffffffffffff, e64, success, next.String())
}

func main() {
	f, err := os.CreateTemp("", "golean-big-rat-ieee-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			fmt.Fprintln(&input, c.N, c.D, c.Bits)
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-math-big-rat-ieee", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d Rat IEEE rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, e := range []int{-1100, -1077, -1076, -1075, -1074, -1022, -180, -152, -151, -150, -149, -126, -1, 0, 103, 104, 970, 971, 1024, 1060} {
		for _, sig := range []string{"0", "1", "-1", "3", "-5", "33554431", "18014398509481983"} {
			for _, scale := range []int64{1, 3} {
				n, d := parse(sig), big.NewInt(scale)
				if e < 0 {
					d.Lsh(d, uint(-e))
				} else {
					n.Lsh(n, uint(e))
				}
				for _, word := range []uint64{0, 1 << 63, 1, 0x800fffffffffffff, 0x7ff0000000000000, 0x7ff8000000000001, 0x7fefffffffffffff} {
					fixed = append(fixed, fixture{n.String(), d.String(), word, ""})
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
				n := big.NewInt(int64(r.Uint64()))
				d := big.NewInt(int64(r.Uint64()>>1) | 1)
				if i%4 == 0 {
					d.SetInt64(1)
				}
				exp := r.Intn(2501) - 1250
				if exp < 0 {
					d.Lsh(d, uint(-exp))
				} else {
					n.Lsh(n, uint(exp))
				}
				rows[i] = fixture{n.String(), d.String(), r.Uint64(), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RAT_IEEE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanRatIEEE", "difftest/math/big/rat-ieee/testdata/rat_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
