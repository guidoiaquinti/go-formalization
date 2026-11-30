package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Text, Want            string
	Base, Precision, Mode int
}

func main() {
	file, err := os.CreateTemp("", "golean-float-scan-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprint(&input, row.Base, " ", row.Precision, " ", row.Mode)
			for _, octet := range []byte(row.Text) {
				fmt.Fprint(&input, " ", octet)
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-math-big-float-scan-internal", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Float.scan rows\n", label, len(rows))
	}

	bases := []int{0, 2, 8, 10, 16}
	inputs := []string{"", "+", "-", ".", "-.", "Inf", "-Inf", "nan", "0", "-0", "0.", ".0", "5", ".1", "-0.010", "+1.5e+2", "0.5p-2", "0x1.fp3", "0b101.01p-3", "0o7.4p1", "0xff", "0x", "0x.", "0b2", "0o78", "0b_1", "12_34", "1__2", "1_.2", "1._2", "1p+", "1e_2", "1e+-2", "1e2_", "1p2147483647", "1p-2147483650", "1\xff", "1\x00", "1.2\n3"}
	var fixed []fixture
	for _, base := range bases {
		for _, input := range inputs {
			for mode := range 6 {
				for _, prec := range []int{0, 1, 2, 5, 20, 53, 67, 128} {
					fixed = append(fixed, fixture{Text: input, Base: base, Precision: prec, Mode: mode})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				base := bases[rng.Intn(len(bases))]
				var input strings.Builder
				if rng.Intn(3) == 0 {
					input.WriteByte(byte("+-"[rng.Intn(2)]))
				}
				radix := base
				if radix == 0 {
					j := rng.Intn(4)
					input.WriteString([]string{"0b", "0o", "", "0x"}[j])
					radix = []int{2, 8, 10, 16}[j]
				}
				for j := 0; j < 1+rng.Intn(30); j++ {
					if j == 2 && i%2 == 0 {
						input.WriteByte('.')
					}
					input.WriteByte("0123456789abcdef"[rng.Intn(radix)])
				}
				if i%2 == 0 {
					if radix != 16 && i%4 == 0 {
						fmt.Fprintf(&input, "%c%+d", "eE"[rng.Intn(2)], rng.Intn(41)-20)
					} else {
						fmt.Fprintf(&input, "%c%+d", "pP"[rng.Intn(2)], rng.Intn(63)-31)
					}
				}
				if i%5 == 0 {
					input.WriteByte(byte(rng.Intn(256)))
				}
				rows[i] = fixture{Text: input.String(), Base: base, Precision: rng.Intn(180), Mode: rng.Intn(6)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_FLOAT_SCAN_INTERNAL", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatScanInternal", "difftest/math/big/float-scan-internal/testdata/scan_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
