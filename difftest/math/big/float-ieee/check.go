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
	Kind, Offset, Mode int
	Negative           bool
	Significand, Want  string
}

func oracle(c fixture) string {
	switch c.Kind {
	case 0:
		if c.Negative {
			return "2147483648:0|9223372036854775808:0"
		}
		return "0:0|0:0"
	case 2:
		sign := 1
		if c.Negative {
			sign = -1
		}
		return fmt.Sprintf("%d:0|%d:0", math.Float32bits(float32(math.Inf(sign))), math.Float64bits(math.Inf(sign)))
	}
	n, ok := new(big.Int).SetString(c.Significand, 10)
	if !ok {
		log.Fatal(c.Significand)
	}
	d := big.NewInt(1)
	if c.Offset < 0 {
		d.Lsh(d, uint(-c.Offset))
	} else {
		n.Lsh(n, uint(c.Offset))
	}
	if c.Negative {
		n.Neg(n)
	}
	x := new(big.Rat).SetFrac(n, d)
	// Rat produces the result by quotient/remainder arithmetic, independently
	// of Float's mantissa precision adjustment.
	f32, _ := x.Float32()
	f64, _ := x.Float64()
	accuracy := func(v float64) int {
		if math.IsInf(v, 1) {
			return 1
		}
		if math.IsInf(v, -1) {
			return -1
		}
		return new(big.Rat).SetFloat64(v).Cmp(x)
	}
	return fmt.Sprintf("%d:%d|%d:%d", math.Float32bits(f32), accuracy(float64(f32)), math.Float64bits(f64), accuracy(f64))
}

func main() {
	f, err := os.CreateTemp("", "golean-float-ieee-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			sign := 0
			if c.Negative {
				sign = 1
			}
			fmt.Fprintln(&input, c.Kind, sign, c.Significand, c.Offset, c.Mode)
			must(enc.Encode(c))
		}
		for i, actual := range check.LeanRows("godiff-math-big-float-ieee", len(rows), strings.NewReader(input.String())) {
			if actual != rows[i].Want {
				log.Fatalf("%s case %+v got %q", label, rows[i], actual)
			}
		}
		fmt.Printf("%s: %d IEEE conversions\n", label, len(rows))
	}
	var fixed []fixture
	for kind := range 3 {
		for _, sign := range []bool{false, true} {
			for mode := range 6 {
				for _, offset := range []int{-1076, -1075, -1074, -1050, -1023, 970, 971, 972, -151, -150, -149, -127, 103, 104, 105} {
					for _, sig := range []string{"1", "3", "16777215", "16777217", "33554431", "9007199254740991", "9007199254740993", "18014398509481983"} {
						fixed = append(fixed, fixture{kind, offset, mode, sign, sig, ""})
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
				n := new(big.Int).SetUint64(r.Uint64() | 1)
				if i%2 == 0 {
					high := new(big.Int).SetUint64(r.Uint64())
					n.Or(n, high.Lsh(high, 64))
				}
				kind := 1
				if i%9 == 0 {
					kind = r.Intn(3)
				}
				rows[i] = fixture{kind, r.Intn(2401) - 1200, r.Intn(6), r.Intn(2) == 0, n.String(), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_IEEE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatIEEE", "difftest/math/big/float-ieee/testdata/ieee_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
