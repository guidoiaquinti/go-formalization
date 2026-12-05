package main

import (
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"fmt"
	"log"
	"math/big"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type result struct {
	curve int
	x, y  string
	want  string
}

type wrappedCurve struct{ elliptic.Curve }

func main() {
	var input strings.Builder
	var results []result
	ecdhCurves := map[int]ecdh.Curve{256: ecdh.P256(), 384: ecdh.P384(), 521: ecdh.P521()}
	appendCase := func(curve elliptic.Curve, tag int, x, y *big.Int, valid bool, want, wantError string) {
		key := &ecdsa.PublicKey{Curve: curve, X: x, Y: y}
		got, err := key.Bytes()
		if wantError != "" {
			if got != nil || err == nil || err.Error() != wantError {
				log.Fatalf("curve=%d x=%s y=%s: Go=(%x, %v), want nil and %q", tag, x, y, got, err, wantError)
			}
		} else if err != nil || fmt.Sprintf("%x", got) != want {
			log.Fatalf("curve=%d x=%s y=%s: Go=(%x, %v), want %s", tag, x, y, got, err, want)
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
				log.Fatalf("curve=%d x=%s y=%s: Go ECDH=(%v, %v), want nil and %q", tag, x, y, keyECDH, errECDH, wantECDHError)
			}
		} else {
			if errECDH != nil || keyECDH == nil || keyECDH.Curve() != curveECDH || fmt.Sprintf("%x", keyECDH.Bytes()) != want {
				log.Fatalf("curve=%d x=%s y=%s: Go ECDH=(%v, %v), want key on same curve with bytes %s", tag, x, y, keyECDH, errECDH, want)
			}
			wantECDH = fmt.Sprintf("%d %s", tag, wantECDH)
		}

		flag := 0
		if valid {
			flag = 1
		}
		fmt.Fprintf(&input, "%d %s %s %d\n", tag, x, y, flag)
		results = append(results, result{tag, x.String(), y.String(), want + " | " + wantECDH})
	}
	zero, one, negative := new(big.Int), big.NewInt(1), big.NewInt(-1)
	const unsupported = "ecdsa: curve not supported by PublicKey.Bytes"
	appendCase(nil, 0, zero, zero, false, "unsupported", unsupported)
	appendCase(wrappedCurve{elliptic.P256()}, 0, zero, zero, false, "unsupported", unsupported)
	for _, curve := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		params := curve.Params()
		tag := params.BitSize
		wide := new(big.Int).Lsh(one, uint(tag))
		valid := func(x, y *big.Int) {
			width := 2 * ((tag + 7) / 8)
			appendCase(curve, tag, x, y, true, fmt.Sprintf("04%0*x%0*x", width, x, width, y), "")
		}
		valid(params.Gx, params.Gy)
		appendCase(curve, tag, negative, wide, false, "negative coordinate", "negative coordinate")
		appendCase(curve, tag, wide, negative, false, "negative coordinate", "negative coordinate")
		appendCase(curve, tag, wide, zero, false, "overflowing coordinate", "overflowing coordinate")
		appendCase(curve, tag, zero, wide, false, "overflowing coordinate", "overflowing coordinate")
		appendCase(curve, tag, zero, zero, false, "invalid point", fmt.Sprintf("P%d point not on curve", tag))
		nMinusOne := new(big.Int).Sub(params.N, one)
		for _, seed := range []uint64{17, 103, 2027} {
			random := rand.New(rand.NewPCG(seed, uint64(tag)))
			raw := make([]byte, (tag+7)/8)
			for range 4200 {
				for i := range raw {
					raw[i] = byte(random.Uint32())
				}
				scalar := new(big.Int).SetBytes(raw)
				scalar.Mod(scalar, nMinusOne).Add(scalar, one)
				valid(curve.ScalarBaseMult(scalar.Bytes()))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-public-key-bytes", len(results), strings.NewReader(input.String())) {
		row := results[i]
		if got != row.want {
			log.Fatalf("curve=%d x=%s y=%s: Lean=%q, want %q", row.curve, row.x, row.y, got, row.want)
		}
	}
	fmt.Printf("%d ECDSA public-key encoding and ECDH conversion cases matched in Go and Lean\n", len(results))
}
