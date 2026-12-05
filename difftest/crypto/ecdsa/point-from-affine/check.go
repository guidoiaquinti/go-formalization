package main

import (
	"fmt"
	"log"
	"math/big"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type result struct {
	profile, want string
}

func run() error {
	var input, goInput strings.Builder
	var rows []result
	zero, one, negative := new(big.Int), big.NewInt(1), big.NewInt(-1)
	for _, bits := range []int{224, 256, 384, 521} {
		width := (bits + 7) / 8
		limit := new(big.Int).Lsh(one, uint(bits))
		max := new(big.Int).Sub(limit, one)
		record := func(x, y *big.Int) {
			var want string
			switch {
			case x.Cmp(zero) < 0 || y.Cmp(zero) < 0:
				want = "negative coordinate"
			case x.Cmp(limit) >= 0 || y.Cmp(limit) >= 0:
				want = "overflowing coordinate"
			default:
				want = fmt.Sprintf("04%0*x%0*x", 2*width, x, 2*width, y)
			}
			profile := fmt.Sprintf("%d %s %s", bits, x, y)
			fmt.Fprintln(&input, profile)
			fmt.Fprintf(&goInput, "%s\t%s\n", profile, want)
			rows = append(rows, result{profile, want})
		}
		for _, pair := range [][2]*big.Int{{zero, zero}, {one, max}, {max, one}, {limit, zero},
			{zero, limit}, {negative, zero}, {negative, limit}, {limit, negative}} {
			record(pair[0], pair[1])
		}
		for _, seed := range []uint64{17, 103, 2027} {
			random := rand.New(rand.NewPCG(seed, uint64(bits)))
			raw := make([]byte, width)
			randomCoordinate := func() *big.Int {
				for i := range raw {
					raw[i] = byte(random.Uint32())
				}
				n := new(big.Int).SetBytes(raw)
				n.Mod(n, limit)
				switch random.IntN(4) {
				case 0:
					n.Add(n, limit)
				case 1:
					n.Neg(n)
				}
				return n
			}
			for range 4200 {
				record(randomCoordinate(), randomCoordinate())
			}
		}
	}
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-point-from-affine", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want {
			return fmt.Errorf("%s: Lean=%q, want %q", row.profile, got, row.want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-ecdsa-from-affine-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "input")
	if err := os.WriteFile(path, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_ECDSA_FROM_AFFINE_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_ECDSA_FROM_AFFINE_INPUT")
	const fixture = "difftest/crypto/ecdsa/point-from-affine/testdata/affine_test.go"
	if err := check.TestInPackage("crypto/ecdsa", "TestGoLeanPointFromAffine", fixture); err != nil {
		return err
	}
	fmt.Printf("%d affine encoding cases matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
