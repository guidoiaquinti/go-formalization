package main

import (
	"crypto/ecdh"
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
	curve, point int
	scalar       string
	want         string
}

type wrappedCurve struct{ elliptic.Curve }

func main() {
	var input, helperInput strings.Builder
	var results []result
	ecdhCurves := map[int]ecdh.Curve{256: ecdh.P256(), 384: ecdh.P384(), 521: ecdh.P521()}
	appendCase := func(curve elliptic.Curve, tag, point int, scalar *big.Int, want, wantError string) {
		key := &ecdsa.PrivateKey{PublicKey: ecdsa.PublicKey{Curve: curve}, D: scalar}
		if tag != 0 {
			params := curve.Params()
			key.X, key.Y = params.Gx, params.Gy
			switch point {
			case 1:
				key.X = big.NewInt(-1)
			case 2:
				key.Y = new(big.Int).Lsh(big.NewInt(1), uint(tag))
			case 3:
				key.X, key.Y = new(big.Int), new(big.Int)
			}
		}
		got, err := key.Bytes()
		if wantError != "" {
			if got != nil || err == nil || err.Error() != wantError {
				log.Fatalf("curve=%d point=%d D=%s: Go=(%x, %v), want nil and %q", tag, point, scalar, got, err, wantError)
			}
		} else if err != nil || fmt.Sprintf("%x", got) != want {
			log.Fatalf("curve=%d point=%d D=%s: Go=(%x, %v), want %s", tag, point, scalar, got, err, want)
		}
		keyECDH, errECDH := key.ECDH()
		curveECDH := ecdhCurves[tag]
		wantECDH, wantECDHError := want, wantError
		if curveECDH == nil {
			wantECDH = "unsupported ECDH curve"
			wantECDHError = "ecdsa: unsupported curve by crypto/ecdh"
		}
		if wantECDHError != "" {
			if keyECDH != nil || errECDH == nil || errECDH.Error() != wantECDHError {
				log.Fatalf("curve=%d point=%d D=%s: Go ECDH=(%v, %v), want nil and %q", tag, point, scalar, keyECDH, errECDH, wantECDHError)
			}
		} else {
			if errECDH != nil || keyECDH == nil || keyECDH.Curve() != curveECDH || fmt.Sprintf("%x", keyECDH.Bytes()) != want {
				log.Fatalf("curve=%d point=%d D=%s: Go ECDH=(%v, %v), want key on same curve with bytes %s", tag, point, scalar, keyECDH, errECDH, want)
			}
			wantECDH = fmt.Sprintf("%d %s", tag, wantECDH)
		}

		fmt.Fprintf(&input, "%d %d %s\n", tag, point, scalar)
		if tag != 0 {
			expect := want
			if wantError != "" {
				expect = "error " + wantError
			}
			fmt.Fprintf(&helperInput, "%d %d %s\t%s\n", tag, point, scalar, expect)
		}
		results = append(results, result{tag, point, scalar.String(), want + " | " + wantECDH})
	}
	one := big.NewInt(1)
	appendCase(nil, 0, 0, one, "unsupported", "ecdsa: curve not supported by PrivateKey.Bytes")
	appendCase(wrappedCurve{elliptic.P256()}, 0, 0, one, "unsupported", "ecdsa: curve not supported by PrivateKey.Bytes")
	for _, curve := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		tag := curve.Params().BitSize
		n := curve.Params().N
		maxBits := new(big.Int).Lsh(one, uint(tag))
		maxScalar := new(big.Int).Sub(n, one)
		valid := func(scalar *big.Int) {
			width := 2 * ((tag + 7) / 8)
			appendCase(curve, tag, 0, scalar, fmt.Sprintf("%0*x", width, scalar), "")
		}
		for _, scalar := range []*big.Int{one, big.NewInt(255), big.NewInt(256), maxScalar} {
			valid(scalar)
		}
		for _, scalar := range []*big.Int{big.NewInt(-1), new(big.Int)} {
			appendCase(curve, tag, 0, scalar, "nonpositive", "ecdsa: private key scalar is zero or negative")
		}
		for _, scalar := range []*big.Int{maxBits, new(big.Int).Neg(maxBits)} {
			appendCase(curve, tag, 0, scalar, "too large", "ecdsa: private key scalar too large")
		}
		appendCase(curve, tag, 0, n, "out of range", "input overflows the modulus")
		appendCase(curve, tag, 1, maxBits, "negative coordinate", "negative coordinate")
		appendCase(curve, tag, 2, maxBits, "overflowing coordinate", "overflowing coordinate")
		appendCase(curve, tag, 3, n, "invalid point", fmt.Sprintf("P%d point not on curve", tag))
		for _, seed := range []uint64{17, 103, 2027} {
			random := rand.New(rand.NewPCG(seed, uint64(tag)))
			raw := make([]byte, (tag+7)/8)
			for range 4200 {
				for i := range raw {
					raw[i] = byte(random.Uint32())
				}
				scalar := new(big.Int).SetBytes(raw)
				scalar.Mod(scalar, maxScalar).Add(scalar, one)
				valid(scalar)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-private-key-bytes", len(results), strings.NewReader(input.String())) {
		row := results[i]
		if got != row.want {
			log.Fatalf("curve=%d point=%d D=%s: Lean=%q, want %q", row.curve, row.point, row.scalar, got, row.want)
		}
	}
	if err := checkHelper(helperInput.String()); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d ECDSA private-key encoding and ECDH conversion cases matched in Go and Lean\n", len(results))
}

func checkHelper(input string) error {
	dir, err := os.MkdirTemp("", "golean-ecdsa-private-key-bytes-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "input")
	if err := os.WriteFile(path, []byte(input), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_ECDSA_PRIVATE_KEY_BYTES_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_ECDSA_PRIVATE_KEY_BYTES_INPUT")
	const fixture = "difftest/crypto/ecdsa/private-key-bytes/testdata/helper_test.go"
	return check.TestInPackage("crypto/ecdsa", "TestGoLeanPrivateKeyBytesHelper", fixture)
}
