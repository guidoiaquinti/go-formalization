package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/bits"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Form, Sign, Exp, Acc, Mode int
	Prec                       uint32
	Lo, Hi                     uint64
	Want                       string
}

func main() {
	f, err := os.CreateTemp("", "golean-float-observers-")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			if c.Form == 1 {
				if c.Hi != 0 {
					c.Hi |= 1 << 63
				} else {
					c.Lo |= 1 << 63
				}
				c.Prec = max(c.Prec, uint32(minimum(*c)))
			}
			c.Want = oracle(*c)
			fmt.Fprintln(&input, c.Form, c.Sign, c.Prec, c.Exp, c.Lo, c.Hi, c.Acc, c.Mode)
		}
		for i, got := range check.LeanRows("godiff-big-float-observers", len(rows), &input) {
			c := rows[i]
			if got != c.Want {
				log.Fatalf("%s row %d %+v: got %q expected %q", label, i, c, got, c.Want)
			}
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d floating metadata observations\n", label, len(rows))
	}
	var fixed []fixture
	for tag := range 3 {
		for neg := range 2 {
			for _, exp := range []int{math.MinInt32, -1, 0, 1, 63, 64, 65, 127, 128, 129, math.MaxInt32} {
				for _, mant := range [][2]uint64{{0, 0}, {1, 0}, {1 << 31, 0}, {0, 1 << 63}, {1, 1 << 63}, {0, 1<<63 | 1}} {
					for _, prec := range []uint32{0, 1, 64, 128, math.MaxUint32} {
						fixed = append(fixed, fixture{tag, neg, exp, neg - 1, tag, prec, mant[0], mant[1], ""})
					}
				}
			}
		}
	}
	for raw := range 256 {
		fixed = append(fixed, fixture{Form: 0, Acc: raw - 128, Mode: raw})
	}
	compare("boundaries and complete enum domains", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				lo, hi := r.Uint64(), r.Uint64()
				if i%3 == 0 {
					lo = 0
				}
				if i%2 == 0 {
					hi = 0
				}
				rows[i] = fixture{r.Intn(3), r.Intn(2), r.Intn(300) - 100, r.Intn(256) - 128, r.Intn(256), uint32(r.Intn(200)), lo, hi, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_FLOAT_OBSERVERS", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatObservers", "difftest/math/big/float-observers/testdata/observe_test.go"))
}

func minimum(c fixture) int {
	if c.Form != 1 {
		return 0
	}
	if c.Hi == 0 {
		return 64 - bits.TrailingZeros64(c.Lo)
	}
	if c.Lo == 0 {
		return 64 - bits.TrailingZeros64(c.Hi)
	}
	return 128 - bits.TrailingZeros64(c.Lo)
}

func oracle(c fixture) string {
	prec := minimum(c)
	sign := 0
	if c.Form != 0 {
		sign = 1 - 2*c.Sign
	}
	integer := c.Form == 0 || c.Form == 1 && c.Exp >= prec
	acc := fmt.Sprintf("Accuracy(%d)", c.Acc)
	if c.Acc >= -1 && c.Acc <= 1 {
		acc = [3]string{"Below", "Exact", "Above"}[c.Acc+1]
	}
	mode := fmt.Sprintf("RoundingMode(%d)", c.Mode)
	if c.Mode < 6 {
		mode = [6]string{"ToNearestEven", "ToNearestAway", "ToZero", "AwayFromZero", "ToNegativeInf", "ToPositiveInf"}[c.Mode]
	}
	return fmt.Sprintf("%d|%t|%t|%t|%d|%d|%d|%d|%s|%s", sign, c.Sign != 0, c.Form == 2, integer, c.Prec, prec, c.Acc, c.Mode, acc, mode)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
