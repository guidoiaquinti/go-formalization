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
	Operation                     int
	Base, Exponent, Modulus, Want string
}

func main() {
	file, err := os.CreateTemp("", "golean-nat-exponent-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprintln(&input, row.Operation, row.Base, row.Exponent, row.Modulus)
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-exponent", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d natural exponent rows\n", label, len(rows))
	}
	bit := func(n int) *big.Int { return new(big.Int).Lsh(big.NewInt(1), uint(n)) }
	var fixed []fixture
	for _, base := range []string{"0", "1", "2", "3", "255", "256", "300", bit(128).String()} {
		for _, y := range []string{"0", "1", "2", "5", "23", bit(strconv.IntSize).String(), new(big.Int).Add(bit(128), big.NewInt(7)).String()} {
			for _, modulus := range []int64{0, 1, 2, 3, 4, 6, 64, 168, 255, 256, 257, 65538} {
				if modulus != 0 || len(y) < 3 {
					fixed = append(fixed, fixture{Base: base, Exponent: y, Modulus: strconv.FormatInt(modulus, 10)})
				}
				if modulus > 1 && modulus%2 != 0 {
					fixed = append(fixed, fixture{Operation: 1, Base: base, Exponent: y, Modulus: strconv.FormatInt(modulus, 10)})
				}
				if modulus > 0 && modulus%2 == 0 && modulus&(modulus-1) != 0 {
					fixed = append(fixed, fixture{Operation: 2, Base: base, Exponent: y, Modulus: strconv.FormatInt(modulus, 10)})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		natural := func(bytes int) *big.Int {
			raw := make([]byte, rng.Intn(bytes+1))
			_, err := rng.Read(raw)
			must(err)
			return new(big.Int).SetBytes(raw)
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				base, exponent, modulus := natural(32), natural(32), natural(32)
				operation := i % 3
				switch operation {
				case 0:
					switch i / 3 % 5 {
					case 0:
						modulus.SetInt64(0)
					case 1:
						modulus.Set(bit(rng.Intn(257)))
					}
					if modulus.Sign() == 0 {
						exponent.SetUint64(uint64(rng.Intn(33)))
					}
				case 1, 2:
					modulus.SetBit(modulus, 0, 1)
					if modulus.Cmp(big.NewInt(1)) == 0 {
						modulus.SetInt64(3)
					}
					if operation == 2 {
						modulus.Lsh(modulus, uint(1+rng.Intn(128)))
					}
				}
				rows[i] = fixture{Operation: operation, Base: base.String(), Exponent: exponent.String(), Modulus: modulus.String()}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_BIG_NAT_EXPONENT", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatExponent", "difftest/math/big/nat-exponent/testdata/nat_exponent_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
