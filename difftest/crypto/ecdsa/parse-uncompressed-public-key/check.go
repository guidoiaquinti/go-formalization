package main

import (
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
	writeRow := func(mode, tag, valid int, raw []byte, want string) {
		fmt.Fprintf(&input, "%d %d %d", mode, tag, valid)
		for _, b := range raw {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		rows = append(rows, result{tag, raw, want})
	}
	helper := func(tag int, raw []byte, want, wantError string) {
		valid := 1
		expected := want
		if wantError != "" {
			valid = 0
			expected = "error " + wantError
		}
		writeRow(1, tag, valid, raw, want)
		fmt.Fprintf(&helperInput, "%d\t%x\t%s\n", tag, raw, expected)
	}

	record := func(curve elliptic.Curve, tag int, raw []byte, x, y *big.Int, want, wantError string) {
		key, err := ecdsa.ParseUncompressedPublicKey(curve, raw)
		valid := 0
		if wantError != "" {
			if key != nil || err == nil || err.Error() != wantError {
				log.Fatalf("curve=%d input=%x: Go=(%v, %v), want nil and %q", tag, raw, key, err, wantError)
			}
		} else {
			if err != nil || key == nil || key.Curve != curve || key.X.Cmp(x) != 0 || key.Y.Cmp(y) != 0 {
				log.Fatalf("curve=%d input=%x: Go=(%v, %v), want (%s, %s)", tag, raw, key, err, x, y)
			}
			valid = 1
			want = x.String() + " " + y.String()
		}
		writeRow(0, tag, valid, raw, want)
		if tag != 0 && len(raw) != 0 && raw[0] == 4 {
			helper(tag, raw, want, wantError)
		}
	}
	const prefix = "ecdsa: invalid uncompressed public key"
	const unsupported = "ecdsa: curve not supported by ParseUncompressedPublicKey"
	for _, curve := range []elliptic.Curve{nil, wrappedCurve{elliptic.P256()}} {
		record(curve, 0, nil, nil, nil, "prefix", prefix)
		record(curve, 0, []byte{4}, nil, nil, "unsupported", unsupported)
	}
	one := big.NewInt(1)
	for _, curve := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		params := curve.Params()
		tag := params.BitSize
		width := (tag + 7) / 8
		valid := func(x, y *big.Int) {
			raw := make([]byte, 1+2*width)
			raw[0] = 4
			x.FillBytes(raw[1 : 1+width])
			y.FillBytes(raw[1+width:])
			record(curve, tag, raw, x, y, "", "")
		}
		valid(params.Gx, params.Gy)
		helper(tag, nil, "encoding", "ecdsa: invalid public key encoding")
		helper(tag, []byte{0}, "encoding", "ecdsa: invalid public key encoding")
		helper(tag, []byte{2}, "length", fmt.Sprintf("invalid P%d point encoding", tag))
		compressed := elliptic.MarshalCompressed(curve, params.Gx, params.Gy)
		helper(tag, compressed, params.Gx.String()+" 0", "")
		flipped := append([]byte(nil), compressed...)
		flipped[0] ^= 1
		helper(tag, flipped, params.Gx.String()+" 0", "")

		record(curve, tag, nil, nil, nil, "prefix", prefix)
		record(curve, tag, []byte{0}, nil, nil, "prefix", prefix)
		record(curve, tag, elliptic.MarshalCompressed(curve, params.Gx, params.Gy), nil, nil, "prefix", prefix)
		for _, length := range []int{1, 2 * width, 2 + 2*width} {
			raw := make([]byte, length)
			raw[0] = 4
			record(curve, tag, raw, nil, nil, "length", fmt.Sprintf("invalid P%d point encoding", tag))
		}
		raw := make([]byte, 1+2*width)
		raw[0] = 4
		record(curve, tag, raw, nil, nil, "point", fmt.Sprintf("P%d point not on curve", tag))
		nMinusOne := new(big.Int).Sub(params.N, one)
		for _, seed := range []uint64{17, 103, 2027} {
			random := rand.New(rand.NewPCG(seed, uint64(tag)))
			scalarBytes := make([]byte, width)
			for range 4200 {
				for i := range scalarBytes {
					scalarBytes[i] = byte(random.Uint32())
				}
				scalar := new(big.Int).SetBytes(scalarBytes)
				scalar.Mod(scalar, nMinusOne).Add(scalar, one)
				valid(curve.ScalarBaseMult(scalar.Bytes()))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-parse-uncompressed-public-key", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want {
			log.Fatalf("curve=%d input=%x: Lean=%q, want %q", row.curve, row.raw, got, row.want)
		}
	}
	if err := checkHelper(helperInput.String()); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d combined public and helper parsing cases matched in Go and Lean\n", len(rows))
}

func checkHelper(input string) error {
	dir, err := os.MkdirTemp("", "golean-ecdsa-parse-public-helper-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "input")
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_ECDSA_PARSE_PUBLIC_HELPER", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_ECDSA_PARSE_PUBLIC_HELPER")
	const fixture = "difftest/crypto/ecdsa/parse-uncompressed-public-key/testdata/helper_test.go"
	return check.TestInPackage("crypto/ecdsa", "TestGoLeanParseUncompressedPublicKeyHelper", fixture)
}
