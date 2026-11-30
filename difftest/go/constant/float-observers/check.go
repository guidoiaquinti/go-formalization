package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"
	"runtime"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const target = "godiff-go-constant-float-observers"

type row struct {
	Tag, Exp, Precision int
	N, D, Want          string
}

func fixture(tag int, n, d *big.Int, exp int) row {
	return row{Tag: tag, Exp: exp, Precision: max(1, n.BitLen()), N: n.String(), D: d.String()}
}

func boundaries() []row {
	one := big.NewInt(1)
	var rows []row
	for _, n := range []int64{math.MinInt64, math.MinInt64 + 1, -(1 << 53) - 1, -(1 << 24) - 1,
		-1, 0, 1, 1 << 24, (1 << 24) + 1, 1 << 53, (1 << 53) + 1, math.MaxInt64 - 1, math.MaxInt64} {
		rows = append(rows, fixture(0, big.NewInt(n), one, 0))
	}
	for _, bits := range []uint{23, 24, 25, 52, 53, 54, 127, 128, 510, 511, 512, 513, 1023, 1024} {
		top := new(big.Int).Lsh(one, bits)
		for delta := int64(-3); delta <= 3; delta++ {
			n := new(big.Int).Add(top, big.NewInt(delta))
			rows = append(rows, fixture(1, n, one, 0), fixture(1, n.Neg(n), one, 0))
		}
	}
	for _, exp := range []int{-1076, -1075, -1074, -1073, -1023, -1022, -151, -150, -149, -127, -126, -1, 0, 1, 126, 127, 128, 1023, 1024} {
		for _, n := range []int64{-15, -3, -1, 1, 3, 15, (1 << 24) - 1, (1 << 25) - 1, (1 << 53) - 1} {
			rows = append(rows, fixture(3, big.NewInt(n), one, exp))
			num := new(big.Int).Lsh(big.NewInt(n), uint(max(0, exp)))
			den := new(big.Int).Lsh(one, uint(max(0, -exp)))
			rows = append(rows, fixture(2, num, den, 0))
		}
	}
	for tag := 4; tag <= 8; tag++ {
		rows = append(rows, fixture(tag, one, one, 0), fixture(tag, big.NewInt(-1), one, 0))
	}
	return rows
}

func main() {
	profile := 0
	switch runtime.GOARCH {
	case "arm64":
		profile = 1
	case "amd64":
	default:
		log.Fatalf("unsupported int64 conversion profile %s", runtime.GOARCH)
	}
	file, err := os.CreateTemp("", "golean-constant-float-observers-*.gob")
	must(err)
	defer os.Remove(file.Name())
	buffer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(buffer)
	compare := func(label string, rows []row) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, profile, c.Tag, c.N, c.D, c.Exp, c.Precision)
		}
		for i, result := range check.LeanRows(target, len(rows), &input) {
			rows[i].Want = result
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]row, 10000)
			for i := range rows {
				tag := rng.Intn(9)
				if i >= 5000 {
					tag = 3 + rng.Intn(3)
				}
				n := big.NewInt(int64(rng.Uint64()))
				d := big.NewInt(1)
				exp := 0
				switch tag {
				case 1, 2, 3:
					n.Lsh(n, uint(rng.Intn(1100)))
					n.Add(n, new(big.Int).SetUint64(rng.Uint64()))
				}
				switch tag {
				case 2:
					d.SetUint64(rng.Uint64() | 1)
					d.Lsh(d, uint(rng.Intn(1550)))
				case 3:
					if n.Sign() == 0 {
						n.SetInt64(1)
					}
					exp = rng.Intn(3400) - 2250
				}
				rows[i] = fixture(tag, n, d, exp)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buffer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_FLOAT_OBSERVERS", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanFloatObservers", "difftest/go/constant/float-observers/testdata/observers_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
