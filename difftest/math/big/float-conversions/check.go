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
	Kind, Offset      int
	Negative          bool
	Significand, Want string
}

func oracle(c fixture) string {
	if c.Kind == 0 {
		return "0:0|0:0|0:0|0/1:0"
	}
	if c.Kind == 2 {
		if c.Negative {
			return "0:1|-9223372036854775808:1|nil:1|nil:1"
		}
		return "18446744073709551615:-1|9223372036854775807:-1|nil:-1|nil:-1"
	}
	sig, ok := new(big.Int).SetString(c.Significand, 10)
	if !ok {
		log.Fatal("bad significand", c.Significand)
	}
	n, d := new(big.Int).Set(sig), big.NewInt(1)
	if c.Offset > 0 {
		n.Lsh(n, uint(c.Offset))
	} else {
		d.Lsh(d, uint(-c.Offset))
	}
	if c.Negative {
		n.Neg(n)
	}
	q := new(big.Rat).SetFrac(n, d)
	fraction := q.String()
	t := new(big.Int).Quo(q.Num(), q.Denom())
	accuracy := new(big.Rat).SetInt(t).Cmp(q)
	signed, sacc := t.Int64(), accuracy
	switch {
	case q.Cmp(new(big.Rat).SetInt64(math.MinInt64)) < 0:
		signed, sacc = math.MinInt64, 1
	case q.Cmp(new(big.Rat).SetInt64(math.MaxInt64)) > 0:
		signed, sacc = math.MaxInt64, -1
	}
	unsigned, uacc := t.Uint64(), -1
	switch {
	case c.Negative:
		unsigned, uacc = 0, 1
	case !t.IsUint64():
		unsigned = math.MaxUint64
	case t.Sign() != 0 && sig.BitLen() <= 64:
		uacc = 0
	}
	return fmt.Sprintf("%d:%d|%d:%d|%s:%d|%s:0", unsigned, uacc, signed, sacc, t, accuracy, fraction)
}

func main() {
	f, err := os.CreateTemp("", "golean-float-conversions-*")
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
			fmt.Fprintln(&input, c.Kind, sign, c.Significand, c.Offset)
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-math-big-float-conversions", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d Float conversion rows\n", label, len(rows))
	}
	var fixed []fixture
	for kind := range 3 {
		for _, neg := range []bool{false, true} {
			for _, sig := range []string{"1", "3", "17", "18446744073709551615", "18446744073709551617", "36893488147419103231", "340282366920938463463374607431768211455"} {
				for _, offset := range []int{-129, -65, -64, -63, -2, -1, 0, 1, 62, 63, 64, 65} {
					fixed = append(fixed, fixture{kind, offset, neg, sig, ""})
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
				sig := new(big.Int).SetUint64(r.Uint64() | 1)
				if i%2 == 0 {
					high := new(big.Int).SetUint64(r.Uint64())
					sig.Or(sig, high.Lsh(high, 64))
				}
				rows[i] = fixture{r.Intn(3), r.Intn(400) - 200, r.Intn(2) == 0, sig.String(), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_FLOAT_CONVERSIONS", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatConversions", "difftest/math/big/float-conversions/testdata/conversions_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
