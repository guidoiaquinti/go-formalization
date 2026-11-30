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
	Mantissa, Digits, Want        string
	Shift, Exponent, Right, Spare int
}

const maxShift = strconv.IntSize - 4

func integer(text string) *big.Int {
	m, ok := new(big.Int).SetString(text, 10)
	if !ok {
		log.Fatalf("invalid fixture integer %q", text)
	}
	return m
}

func exact(m *big.Int, shift int, scale int) string {
	if shift >= 0 {
		m.Lsh(m, uint(shift))
	} else {
		// The exact decimal coefficient uses 2^-k = 5^k / 10^k.
		q := new(big.Int).Exp(big.NewInt(5), big.NewInt(int64(-shift)), nil)
		m.Mul(m, q)
		scale += shift
	}
	body := m.String()
	return fmt.Sprintf("%d:%s", len(body)+scale, strings.TrimRight(body, "0"))
}

func oracle(c fixture) string {
	init := "0:"
	if c.Mantissa != "0" {
		init = exact(integer(c.Mantissa), c.Shift, 0)
	}
	rsh := fmt.Sprintf("%d:", c.Exponent)
	if c.Digits != "" {
		rsh = exact(integer(c.Digits), -c.Right, c.Exponent-len(c.Digits))
	}
	return init + "|" + rsh
}

func main() {
	f, err := os.CreateTemp("", "golean-decimal-convert-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			must(enc.Encode(c))
			fmt.Fprint(&input, strconv.IntSize, " ", c.Mantissa, " ", c.Shift, " ", c.Exponent, " ", c.Right)
			for j := range len(c.Digits) {
				fmt.Fprint(&input, " ", c.Digits[j]-'0')
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-math-big-decimal-convert", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d decimal conversion rows\n", label, len(rows))
	}
	var fixed []fixture
	mants := []string{"0", "1", "2", "7", "10", "48", "1024", "18446744073709551615", "18446744073709551616",
		"340282366920938463463374607431768211455", "340282366920938463463374607431768211456"}
	shifts := []int{-3*maxShift - 1, -2*maxShift - 1, -2 * maxShift, -maxShift - 1, -maxShift, -maxShift + 1, -10, -1, 0, 1, maxShift, 96}
	for i, m := range mants {
		for j, shift := range shifts {
			for k, digits := range []string{"", "1", "12", "125", "99999999999999999999999999999999", "1024", "99001"} {
				for l, right := range []int{0, 1, 2, 10, maxShift - 1, maxShift} {
					exponents := []int{-40, -1, 0, 1, len(digits), 40}
					spare := []int{0, 3, 400}[(j+k+l)%3]
					fixed = append(fixed, fixture{m, digits, "", shift, exponents[(i+j+k+l)%len(exponents)], right, spare})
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
				raw := make([]byte, r.Intn(33))
				_, err := r.Read(raw)
				must(err)
				m := new(big.Int).SetBytes(raw)
				digits := make([]byte, r.Intn(33))
				for j := range digits {
					lo := 0
					if j == 0 || j == len(digits)-1 {
						lo = 1
					}
					digits[j] = byte('0' + lo + r.Intn(10-lo))
				}
				rows[i] = fixture{m.String(), string(digits), "", r.Intn(277) - 181, r.Intn(81) - 40, r.Intn(maxShift + 1), []int{0, 3, 400}[r.Intn(3)]}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_DECIMAL_CONVERT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanDecimalConvert", "difftest/math/big/decimal-convert/testdata/convert_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
