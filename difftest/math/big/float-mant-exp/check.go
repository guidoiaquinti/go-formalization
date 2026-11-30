package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/bits"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind, Precision, Mode, Accuracy int
	Sig                             uint64
	Negative                        bool
	Exp, Delta                      int64
	Want                            string
}

func oracle(c fixture) string {
	wire := func(kind int, exp int64, acc int) string {
		m := "zero"
		if kind == 2 {
			m = "infinity"
		}
		if kind == 1 {
			m = fmt.Sprintf("finite:%d:%d", c.Sig, exp-int64(bits.Len64(c.Sig)))
		}
		return fmt.Sprintf("%s:%t:%d:%d:%d", m, c.Negative, c.Precision, c.Mode, acc)
	}
	if c.Kind != 1 {
		unchanged := wire(c.Kind, 0, c.Accuracy)
		return "0/0/" + unchanged + "|" + unchanged
	}
	result := c.Exp + c.Delta
	kind, acc := 1, 0
	switch {
	case result < math.MinInt32:
		kind, acc = 0, -1
		if c.Negative {
			acc = 1
		}
	case result > math.MaxInt32:
		kind, acc = 2, 1
		if c.Negative {
			acc = -1
		}
	}
	return fmt.Sprintf("%d/%d/%s|%s", c.Exp, c.Exp, wire(1, 0, c.Accuracy), wire(kind, result, acc))
}

func main() {
	f, err := os.CreateTemp("", "golean-float-mant-exp-*")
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
			fmt.Fprintln(&input, c.Kind, sign, c.Sig, c.Exp, c.Precision, c.Mode, c.Accuracy, c.Delta)
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-math-big-float-mant-exp", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d exponent rows\n", label, len(rows))
	}
	deltas := []int64{math.MinInt32, -19, -1, 0, 1, 19, math.MaxInt32}
	if strconv.IntSize == 64 {
		deltas = append(deltas, math.MinInt64, math.MaxInt64)
	}
	var fixed []fixture
	for kind := range 3 {
		for _, neg := range []bool{false, true} {
			for _, sig := range []uint64{1, 3, 17, ^uint64(0)} {
				for _, exp := range []int64{math.MinInt32, math.MinInt32 + 1, -1, 0, 1, math.MaxInt32 - 1, math.MaxInt32} {
					for _, delta := range deltas {
						fixed = append(fixed, fixture{kind, 65, 4, -1, sig, neg, exp, delta, ""})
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
				sig := r.Uint64() | 1
				kind := r.Intn(3)
				prec := bits.Len64(sig) + r.Intn(65)
				if kind != 1 {
					prec = r.Intn(128)
				}
				delta := int64(int32(r.Uint32()))
				if i%5 == 0 {
					delta = deltas[r.Intn(len(deltas))]
				}
				rows[i] = fixture{kind, prec, r.Intn(6), r.Intn(3) - 1, sig, r.Intn(2) == 0,
					int64(int32(r.Uint32())), delta, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_MANT_EXP", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatMantExp", "difftest/math/big/float-mant-exp/testdata/mant_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
