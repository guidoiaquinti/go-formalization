package main

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var uintModulus = new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)

func limit(n int, scale int64) *big.Int {
	bits := new(big.Int).Sub(big.NewInt(int64(n)), big.NewInt(1))
	bits.Mul(bits, big.NewInt(scale)).Mod(bits, uintModulus)
	if bits.Uint64() >= 63 {
		return new(big.Int)
	}
	return new(big.Int).Lsh(big.NewInt(1), uint(bits.Uint64()))
}

func run() error {
	var input, profiles strings.Builder
	var rows []string
	add := func(n int, x int64, bytes []byte) {
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d", strconv.IntSize, n, x)
		filtered := make([]string, 0, len(bytes))
		hasZero := false
		for _, b := range bytes {
			hasZero = hasZero || b == 0
			if b > 0 && b < 128 {
				filtered = append(filtered, strconv.Itoa(int(b)))
			}
			fmt.Fprintf(&row, " %d", b)
		}
		value := big.NewInt(x)
		binaryLimit := limit(n, 8)
		binary := n >= 9 || (value.Cmp(binaryLimit) < 0 && value.Cmp(new(big.Int).Neg(binaryLimit)) >= 0)
		octal := x >= 0 && (n >= 22 || value.Cmp(limit(n, 3)) < 0)
		fmt.Fprintln(&input, row.String())
		want := fmt.Sprintf("%t | %t | %t | [%s]", binary, octal, hasZero, strings.Join(filtered, ","))
		fmt.Fprintf(&profiles, "%s\t%s\n", row.String(), want)
		rows = append(rows, want)
	}

	add(0, 0, nil)
	for first := range 256 {
		add(first%26-1, int64(first), []byte{byte(first)})
		for second := range 256 {
			add((first+second)%26-1, int64(first-second), []byte{byte(first), byte(second)})
		}
	}
	widths := []int{math.MinInt, math.MinInt + 1, -2, -1, 0, 1, 2, 7, 8, 9, 20, 21, 22, 23, math.MaxInt}
	for _, n := range widths {
		values := []int64{math.MinInt64, -1, 0, 1, math.MaxInt64}
		for _, scale := range []int64{3, 8} {
			power := limit(n, scale)
			if power.IsInt64() && power.Sign() > 0 {
				b := power.Int64()
				values = append(values, -b-1, -b, -b+1, b-1, b, b+1)
			}
		}
		for _, x := range values {
			add(n, x, []byte{0, 32, 127, 128, 195, 169, 255})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for i := range 16800 {
			n := random.IntN(32) - 3
			if i%4 == 0 {
				n = int(random.Uint64())
			}
			x := int64(random.Uint64())
			if i%3 == 0 {
				x = int64(random.IntN(512) - 256)
			}
			buf := make([]byte, random.IntN(33))
			for j := range buf {
				if i%2 == 0 {
					buf[j] = byte(random.IntN(127) + 1)
				} else {
					buf[j] = byte(random.Uint32())
				}
			}
			add(n, x, buf)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tar-strconv-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(profiles.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TAR_STRCONV_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TAR_STRCONV_INPUT")
	if err := check.TestInPackage("archive/tar", "TestGoLeanStrconvPredicates", "difftest/archive/tar/strconv-predicates/testdata/predicates_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-tar-strconv-predicates", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			return fmt.Errorf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d tar strconv profiles matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
