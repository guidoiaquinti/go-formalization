package main

import (
	"encoding/binary"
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

type input struct {
	X, Want string
	Above   bool
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func code(b bool) int {
	if b {
		return 1
	}
	return 0
}
func size(x *big.Int, width int) int { return (x.BitLen() + width - 1) / width }

func oracle(x *big.Int, width int, above bool) string {
	n := size(x, width)
	shift := n*width - x.BitLen()
	mantissa := new(big.Int).Lsh(x, uint(shift))
	bits := mantissa.Bytes()
	var top [8]byte
	copy(top[:], bits)
	accuracy := 2*code(above) - 1
	return fmt.Sprintf("%s:%d:%d:%d:%d", mantissa, shift, binary.BigEndian.Uint32(top[:4]), binary.BigEndian.Uint64(top[:]), accuracy)
}

func main() {
	f, err := os.CreateTemp("", "golean-mantissa-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	const width = strconv.IntSize
	compare := func(label string, rows []input) {
		var text strings.Builder
		var want []string
		for i, c := range rows {
			x, ok := new(big.Int).SetString(c.X, 10)
			if !ok {
				log.Fatal(c.X)
			}
			for _, w := range []int{32, 64} {
				fmt.Fprintln(&text, w, size(x, w), x, code(c.Above))
				expected := oracle(x, w, c.Above)
				want = append(want, expected)
				if w == width {
					rows[i].Want = expected
				}
			}
		}
		for i, got := range check.LeanRows("godiff-math-big-mantissa", len(want), strings.NewReader(text.String())) {
			if got != want[i] {
				log.Fatalf("%s row %d: Lean %q, oracle %q", label, i, got, want[i])
			}
		}
		for _, c := range rows {
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d native and %d model mantissa rows\n", label, len(rows), len(want))
	}
	var fixed []input
	for _, width := range []int{32, 64} {
		for n := 1; n <= 4; n++ {
			for shift := range width {
				x := new(big.Int).Lsh(big.NewInt(1), uint(width*n-1-shift))
				y := new(big.Int).Lsh(new(big.Int).Set(x), 1)
				y.Sub(y, big.NewInt(1))
				for _, v := range []*big.Int{x, y} {
					fixed = append(fixed, input{X: v.String()}, input{X: v.String(), Above: true})
				}
			}
		}
	}
	fixed = append(fixed, input{X: "0"}, input{X: "0", Above: true})
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]input, 5000)
			for i := range rows {
				n := 1 + r.Intn(256)
				x := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), uint(n)))
				x.SetBit(x, n-1, 1)
				rows[i] = input{X: x.String(), Above: r.Intn(2) != 0}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_MANTISSA", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanMantissa", "difftest/math/big/mantissa/testdata/mantissa_test.go"))
}
