package main

import (
	"bytes"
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
	bits int
	raw  []byte
	want string
}

func run() error {
	var input, goInput strings.Builder
	var rows []result
	for _, bits := range []int{224, 256, 384, 521} {
		width := (bits + 7) / 8
		record := func(raw []byte) {
			want := "bounds"
			switch {
			case bytes.Equal(raw, []byte{0}):
				want = "infinity"
			case len(raw) >= 1+width:
				want = fmt.Sprintf("%s %s", new(big.Int).SetBytes(raw[1:1+width]), new(big.Int).SetBytes(raw[1+width:]))
			}
			fmt.Fprint(&input, bits)
			for _, b := range raw {
				fmt.Fprint(&input, " ", b)
			}
			input.WriteByte('\n')
			fmt.Fprintf(&goInput, "%d\t%x\t%s\n", bits, raw, want)
			rows = append(rows, result{bits, raw, want})
		}
		record(nil)
		record([]byte{0})
		record([]byte{4})
		for _, length := range []int{width, width + 1, width + 2, 1 + 2*width, 2 + 2*width} {
			record(bytes.Repeat([]byte{0xa5}, length))
		}
		for _, seed := range []uint64{17, 103, 2027} {
			random := rand.New(rand.NewPCG(seed, uint64(bits)))
			for range 4200 {
				raw := make([]byte, random.IntN(3*width+2))
				for i := range raw {
					raw[i] = byte(random.Uint32())
				}
				record(raw)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-point-to-affine", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want {
			return fmt.Errorf("curve=%d input=%x: Lean=%q, want %q", row.bits, row.raw, got, row.want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-ecdsa-affine-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "input")
	if err := os.WriteFile(path, []byte(goInput.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_ECDSA_AFFINE_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_ECDSA_AFFINE_INPUT")
	const fixture = "difftest/crypto/ecdsa/point-to-affine/testdata/affine_test.go"
	if err := check.TestInPackage("crypto/ecdsa", "TestGoLeanPointToAffine", fixture); err != nil {
		return err
	}
	fmt.Printf("%d affine conversion cases matched in Go and Lean\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
