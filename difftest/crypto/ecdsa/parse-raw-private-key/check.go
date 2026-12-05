package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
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
	curve int
	raw   []byte
	want  string
}

type wrappedCurve struct{ elliptic.Curve }

func main() {
	var input, helperInput strings.Builder
	var rows []result
	zero := new(big.Int)
	record := func(curve elliptic.Curve, tag int, raw []byte, d, x, y *big.Int) {
		original := bytes.Clone(raw)
		key, err := ecdsa.ParseRawPrivateKey(curve, raw)
		if !bytes.Equal(raw, original) {
			log.Fatalf("curve=%d input=%x: Go changed raw bytes to %x", tag, original, raw)
		}
		want := "rejected"
		if d == nil {
			x, y = zero, zero
			if key != nil || err == nil {
				log.Fatalf("curve=%d input=%x: Go=(%v, %v), want nil key and error", tag, raw, key, err)
			}
		} else {
			if err != nil || key == nil || key.Curve != curve || key.D.Cmp(d) != 0 || key.X.Cmp(x) != 0 || key.Y.Cmp(y) != 0 {
				log.Fatalf("curve=%d input=%x: Go=(%v, %v), want D=%s X=%s Y=%s", tag, raw, key, err, d, x, y)
			}
			want = fmt.Sprintf("%s %s %s", d, x, y)
		}
		fmt.Fprintf(&input, "%d %s %s", tag, x, y)
		for _, b := range raw {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		if tag != 0 {
			fmt.Fprintf(&helperInput, "%d\t%x\t%s\n", tag, raw, want)
		}
		rows = append(rows, result{tag, raw, want})
	}
	record(nil, 0, nil, nil, nil, nil)
	record(wrappedCurve{elliptic.P256()}, 0, nil, nil, nil, nil)
	one := big.NewInt(1)
	for _, curve := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		params := curve.Params()
		tag := params.BitSize
		width := (tag + 7) / 8
		for _, length := range []int{0, width - 1, width + 1} {
			raw := make([]byte, length)
			if length != 0 {
				raw[length-1] = 1
			}
			record(curve, tag, raw, nil, nil, nil)
		}
		nPlusOne := new(big.Int).Add(params.N, one)
		for _, d := range []*big.Int{zero, params.N, nPlusOne} {
			record(curve, tag, d.FillBytes(make([]byte, width)), nil, nil, nil)
		}
		record(curve, tag, bytes.Repeat([]byte{255}, width), nil, nil, nil)
		nMinusOne := new(big.Int).Sub(params.N, one)
		record(curve, tag, one.FillBytes(make([]byte, width)), one, params.Gx, params.Gy)
		record(curve, tag, nMinusOne.FillBytes(make([]byte, width)), nMinusOne,
			params.Gx, new(big.Int).Sub(params.P, params.Gy))
		for _, seed := range []uint64{17, 103, 2027} {
			random := rand.New(rand.NewPCG(seed, uint64(tag)))
			raw := make([]byte, width)
			for range 4200 {
				for i := range raw {
					raw[i] = byte(random.Uint32())
				}
				scalar := new(big.Int).SetBytes(raw)
				scalar.Mod(scalar, nMinusOne).Add(scalar, one)
				x, y := curve.ScalarBaseMult(scalar.Bytes())
				record(curve, tag, scalar.FillBytes(make([]byte, width)), scalar, x, y)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-parse-raw-private-key", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want {
			log.Fatalf("curve=%d input=%x: Lean=%q, want %q", row.curve, row.raw, got, row.want)
		}
	}
	if err := checkHelper(helperInput.String()); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d ECDSA raw scalar parsing cases matched in Go and Lean\n", len(rows))
}

func checkHelper(input string) error {
	dir, err := os.MkdirTemp("", "golean-ecdsa-parse-raw-helper-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "input")
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_ECDSA_PARSE_RAW_HELPER", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_ECDSA_PARSE_RAW_HELPER")
	const fixture = "difftest/crypto/ecdsa/parse-raw-private-key/testdata/helper_test.go"
	return check.TestInPackage("crypto/ecdsa", "TestGoLeanParseRawPrivateKeyHelper", fixture)
}
