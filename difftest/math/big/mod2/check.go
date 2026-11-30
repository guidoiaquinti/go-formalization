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
	N                         uint
	X, Y, Trunc, Diff, Shared string
}

func main() {
	f, err := os.CreateTemp("", "golean-big-mod2-*")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			row := &rows[i]
			x, _ := new(big.Int).SetString(row.X, 10)
			y, _ := new(big.Int).SetString(row.Y, 10)
			modulus := new(big.Int).Lsh(big.NewInt(1), row.N)
			low := new(big.Int).Mod(x, modulus)
			row.Trunc = low.String()
			row.Shared = "0"
			wordCount := (row.N + strconv.IntSize - 1) / strconv.IntSize
			if row.N%strconv.IntSize != 0 && uint(x.BitLen()) > row.N &&
				uint(x.BitLen()) <= wordCount*strconv.IntSize && uint(low.BitLen()) <= (wordCount-1)*strconv.IntSize {
				row.Shared = modulus.String()
			}
			row.Diff = new(big.Int).Mod(new(big.Int).Sub(x, y), modulus).String()
			must(enc.Encode(row))
			fmt.Fprintln(&input, strconv.IntSize, row.N, row.X, row.Y)
		}
		for i, got := range check.LeanRows("godiff-math-big-mod2", len(rows), strings.NewReader(input.String())) {
			row := rows[i]
			if got != row.Trunc+"|"+row.Diff+"|"+row.Shared {
				log.Fatalf("%s row %+v: Lean %q", label, row, got)
			}
		}
		fmt.Printf("%s: %d modulo-power-of-two rows\n", label, len(rows))
	}
	widths := []uint{0, 1, 7, 31, 32, 33, 63, 64, 65, 127, 128, 129, 191, 192, 193, 255, 256, 257, 385}
	var fixed []fixture
	for _, n := range widths {
		power := new(big.Int).Lsh(big.NewInt(1), n)
		edge := []string{"0", "1", "2", new(big.Int).Sub(power, big.NewInt(1)).String(), power.String(),
			new(big.Int).Add(power, big.NewInt(1)).String(), new(big.Int).Lsh(power, 2).String(),
			"340282366920938463463374607431768211455"}
		for _, x := range edge {
			for _, y := range edge {
				fixed = append(fixed, fixture{N: n, X: x, Y: y})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		value := func() string {
			data := make([]byte, rng.Intn(49))
			_, _ = rng.Read(data)
			return new(big.Int).SetBytes(data).String()
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := uint(rng.Intn(386))
				if rng.Intn(2) == 0 {
					n = widths[rng.Intn(len(widths))]
				}
				rows[i] = fixture{N: n, X: value(), Y: value()}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_MOD2", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanMod2", "difftest/math/big/mod2/testdata/mod2_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
