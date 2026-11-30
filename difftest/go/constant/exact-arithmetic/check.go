package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type operand struct {
	Tag         int
	Numerator   string
	Denominator int64
}

type fixture struct {
	Left, Right operand
	Want        string
}

func oracle(a, b operand) string {
	if a.Tag == 2 || b.Tag == 2 {
		return "unknown|unknown|unknown|unknown"
	}
	parse := func(op operand) *big.Int {
		n, ok := new(big.Int).SetString(op.Numerator, 10)
		if !ok {
			log.Fatalf("bad numerator %q", op.Numerator)
		}
		return n
	}
	x, y := parse(a), parse(b)
	ad, bd := big.NewInt(a.Denominator), big.NewInt(b.Denominator)
	times := func(a, b *big.Int) *big.Int { return new(big.Int).Mul(a, b) }
	rat := func(n, d *big.Int) string {
		if d.Sign() == 0 {
			return "panic:division by zero"
		}
		common := new(big.Int).GCD(nil, nil, n, d)
		if d.Sign() < 0 {
			common.Neg(common)
		}
		nn, dd := new(big.Int).Quo(n, common), new(big.Int).Quo(d, common)
		return fmt.Sprintf("rational:%s/%s", nn, dd)
	}
	tag := func(x *big.Int) string {
		if x.IsInt64() {
			return "small:" + x.String()
		}
		return "large:" + x.String()
	}
	denom := times(ad, bd)
	sum := new(big.Int).Add(times(x, bd), times(y, ad))
	difference := new(big.Int).Sub(times(x, bd), times(y, ad))
	product := times(x, y)
	quotient := rat(times(x, bd), times(y, ad))
	if a.Tag == 0 && b.Tag == 0 {
		return strings.Join([]string{tag(sum), tag(difference), tag(product), quotient}, "|")
	}
	return strings.Join([]string{rat(sum, denom), rat(difference, denom), rat(product, denom), quotient}, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-constant-exact-arithmetic-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(c.Left, c.Right)
			a, b := c.Left, c.Right
			fmt.Fprintln(&input, a.Tag, a.Numerator, a.Denominator, b.Tag, b.Numerator, b.Denominator)
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-go-constant-exact-arithmetic", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d exact arithmetic rows\n", label, len(rows))
	}
	var values []operand
	for _, n := range []string{"-9223372036854775809", "-9223372036854775808", "-2147483648", "-3", "0", "1", "3", "2147483648", "9223372036854775807", "9223372036854775808"} {
		values = append(values, operand{0, n, 1}, operand{1, n, 1}, operand{1, n, 7})
	}
	values = append(values, operand{2, "0", 1})
	var fixed []fixture
	for _, a := range values {
		for _, b := range values {
			fixed = append(fixed, fixture{Left: a, Right: b})
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		draw := func() operand {
			n := big.NewInt(int64(r.Uint64()))
			n.Lsh(n, uint(r.Intn(5)*32))
			if r.Intn(8) == 0 {
				n.SetInt64(int64(r.Intn(17) - 8))
			}
			if r.Intn(3) == 0 {
				return operand{1, n.String(), 1 + r.Int63n(1<<22)}
			}
			return operand{0, n.String(), 1}
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = fixture{Left: draw(), Right: draw()}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_ARITHMETIC", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanExactArithmetic", "difftest/go/constant/exact-arithmetic/testdata/arithmetic_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
