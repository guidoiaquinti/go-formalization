package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const target = "godiff-go-constant-float-string"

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
	for _, exp := range []int{-4096, -1076, -1075, -1074, -1073, -1023, -1022, -53, -52, -51, -23, -10, -6, -1, 0, 1, 127, 1023, 1024, 4096} {
		for _, n := range []int64{-1000001, -1, 1, 3, 15, 999999, 1000001, (1 << 52) - 1, 1 << 52, (1 << 52) + 1, (1 << 53) - 1} {
			rows = append(rows, fixture(1, big.NewInt(n), one, exp))
			num := new(big.Int).Lsh(big.NewInt(n), uint(max(0, exp)))
			den := new(big.Int).Lsh(one, uint(max(0, -exp)))
			rows = append(rows, fixture(0, num, den, 0))
		}
	}
	for _, text := range []string{"0", "0.00009999999999999", "0.0001", "0.000100000000001", "1.0000001",
		"999999.5", "1000000", "1000000.00001", "1e-324", "1e-325", "9.999995e-325",
		"1e309", "9.999994e350", "9.999995e350", "9.999996e350", "1e351"} {
		r, ok := new(big.Rat).SetString(text)
		if !ok {
			log.Fatalf("invalid boundary %q", text)
		}
		rows = append(rows, fixture(0, r.Num(), r.Denom(), 0),
			fixture(0, new(big.Int).Neg(r.Num()), r.Denom(), 0))
	}
	for tag := 2; tag <= 3; tag++ {
		rows = append(rows, fixture(tag, one, one, 0), fixture(tag, big.NewInt(-1), one, 0))
	}
	return rows
}

func nativeProfile() int {
	switch runtime.GOARCH {
	case "arm64":
		return 2
	case "amd64":
		dir, err := os.MkdirTemp("", "golean-float-string-exp-")
		must(err)
		defer os.RemoveAll(dir)
		path := filepath.Join(dir, "profile")
		must(os.Setenv("GOLEAN_MATH_EXP_PROFILE", path))
		const fixtures = "difftest/math/exp/testdata/"
		must(check.TestInPackage("math", "TestGoLeanExpProfile",
			fixtures+"profile_amd64_test.go", fixtures+"observe_profile_amd64_test.go"))
		raw, err := os.ReadFile(path)
		must(err)
		fused, err := strconv.ParseBool(string(raw))
		must(err)
		if fused {
			return 1
		}
		return 0
	default:
		log.Fatalf("unmodeled Go Pow architecture %s", runtime.GOARCH)
		return 0
	}
}

func main() {
	profile := nativeProfile()
	file, err := os.CreateTemp("", "golean-constant-float-string-*.gob")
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
			rows := make([]row, 0, 10000)
			for range 5000 {
				n := new(big.Int).SetUint64(rng.Uint64() | 1)
				if rng.Intn(3) == 0 {
					n.Lsh(n, uint(rng.Intn(750)))
					n.Add(n, new(big.Int).SetUint64(rng.Uint64()))
				}
				if rng.Intn(2) == 0 {
					n.Neg(n)
				}
				d := new(big.Int).SetUint64(rng.Uint64() | 1)
				shift := rng.Intn(3400) - 2200
				rows = append(rows, fixture(1, n, d, shift))
				if shift < 0 {
					d.Lsh(d, uint(-shift))
				} else {
					n.Lsh(n, uint(shift))
				}
				rows = append(rows, fixture(0, n, d, 0))
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buffer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_FLOAT_STRING", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanFloatString", "difftest/go/constant/float-string/testdata/string_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
