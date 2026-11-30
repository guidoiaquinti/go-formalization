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
	U, V, Want string
	Pending    int
}

func main() {
	file, err := os.CreateTemp("", "golean-nat-rem-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			u, _ := new(big.Int).SetString(c.U, 10)
			v, _ := new(big.Int).SetString(c.V, 10)
			receipt := "division by zero"
			if v.Sign() != 0 {
				// QuoRem uses Int division directly.
				_, r := new(big.Int).QuoRem(u, v, new(big.Int))
				receipt = r.String()
			}
			mark := (c.Pending + 3) &^ 3
			c.Want = fmt.Sprintf("%s|%d", receipt, mark)
			must(enc.Encode(c))
			fmt.Fprintln(&input, c.U, c.V, mark)
		}
		for i, result := range check.LeanRows("godiff-math-big-nat-rem", len(rows), strings.NewReader(input.String())) {
			if result != rows[i].Want {
				log.Fatalf("%s row %+v: Lean %q", label, rows[i], result)
			}
		}
		fmt.Printf("%s: %d natural remainder rows\n", label, len(rows))
	}

	wordBits := uint(strconv.IntSize)
	edge := []string{"0", "1", "2", "3"}
	for _, bits := range []uint{1, wordBits, 2 * wordBits, 39 * wordBits, 40 * wordBits, 41 * wordBits} {
		power := new(big.Int).Lsh(big.NewInt(1), bits)
		edge = append(edge, new(big.Int).Sub(power, big.NewInt(1)).String(),
			power.String(), new(big.Int).Add(power, big.NewInt(1)).String())
	}
	var fixed []fixture
	for _, u := range edge {
		for _, v := range edge {
			for _, pending := range []int{0, 5, 11} {
				fixed = append(fixed, fixture{U: u, V: v, Pending: pending})
			}
		}
	}
	compare("fixed", fixed)

	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		value := func() string {
			raw := make([]byte, rng.Intn(81))
			_, _ = rng.Read(raw)
			return new(big.Int).SetBytes(raw).String()
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = fixture{U: value(), V: value(), Pending: []int{0, 5, 11}[rng.Intn(3)]}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_NAT_REM", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatRem", "difftest/math/big/nat-rem/testdata/rem_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
