package main

import (
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	input    string
	receiver int
}

func native(c fixture) (result string) {
	var target *big.Rat
	if c.receiver == 1 {
		target = new(big.Rat)
	}
	if c.receiver == 2 {
		target = big.NewRat(-7, 13)
	}
	defer func() {
		if failure := recover(); failure != nil {
			if _, ok := failure.(runtime.Error); !ok || target != nil {
				panic(failure)
			}
			result = "panic"
		}
	}()
	n, ok := target.SetString(c.input)
	if !ok {
		if n != nil {
			log.Fatalf("%q: failed parse returned a receiver", c.input)
		}
		return "failed"
	}
	if n != target {
		log.Fatalf("%q: parse returned a different receiver", c.input)
	}
	return n.String()
}

func main() {
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, c := range rows {
			fmt.Fprint(&input, c.receiver)
			for _, b := range []byte(c.input) {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-math-big-rat-set-string", len(rows), strings.NewReader(input.String())) {
			c := rows[i]
			if want := native(c); got != want {
				log.Fatalf("%s input %q receiver %d: Lean %q, Go %q", label, c.input, c.receiver, got, want)
			}
		}
		fmt.Printf("%s: %d Rat.SetString fixtures\n", label, len(rows))
	}
	var fixed []fixture
	for _, s := range []string{
		"", "+", "-", ".", "0", "-0", "+0", "1", "-1", "01", "08", ".5", "1.", "-.25", "+0.0", "1_9.0_6", "1_.3", "1._3",
		"0b.1", "0b_1.1", "0o7.4", "0x.8", "0x_1.faP+4", "0x1.0e2", "1.2p-3", "1e+2", "1e_4", "1e5_",
		"1/2", "-0xA/0b10", "+012/0o6", "018/2", "8/012", "1/+2", "1/-2", "1/0", "1/00", "0/2", "2/4", "1/2/3",
		"1/", "/1", "0x/2", "1/0x", "1/0x_20", "1/1_0", "Inf", "nan", "1/2 ", " 1", "\xff", "1\x00",
		"0e9223372036854775807", "0e9223372036854775808", "1e-9223372036854775808", "1e1000001", "1p10000001",
		"1.0e-9223372036854775808", "1p-10000001", "0p10000001",
	} {
		for target := range 3 {
			fixed = append(fixed, fixture{s, target})
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				var s string
				switch i % 4 {
				case 0:
					s = fmt.Sprintf("%d.%06de%d", rng.Intn(10000)-5000, rng.Intn(1000000), rng.Intn(61)-30)
				case 1:
					s = fmt.Sprintf("%#x/%#o", rng.Intn(1000000)-500000, rng.Intn(1000000))
				case 2:
					s = fmt.Sprintf("0x%x.%xp%+d", rng.Intn(65536), rng.Intn(65536), rng.Intn(100)-50)
				default:
					const alphabet = "0123456789abcdefxopPEe+-_/. \xff"
					b := make([]byte, rng.Intn(23))
					for j := range b {
						b[j] = alphabet[rng.Intn(len(alphabet))]
					}
					s = string(b)
				}
				rows[i] = fixture{s, rng.Intn(3)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
}
