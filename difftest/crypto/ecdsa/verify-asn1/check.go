package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"fmt"
	"log"
	"math/big"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type result struct {
	curve int
	hash  string
	sig   string
	want  bool
}

type observedCurve struct {
	elliptic.Curve
	params        *elliptic.CurveParams
	baseMultCalls int
}

func (c *observedCurve) Params() *elliptic.CurveParams {
	return c.params
}

func (c *observedCurve) ScalarBaseMult(scalar []byte) (*big.Int, *big.Int) {
	c.baseMultCalls++
	return c.Curve.ScalarBaseMult(scalar)
}

func main() {
	var input strings.Builder
	var rows []result
	record := func(pub *ecdsa.PublicKey, tag int, hash, sig []byte, want bool) {
		if got := ecdsa.VerifyASN1(pub, hash, sig); got != want {
			log.Fatalf("curve=%d hash=%x sig=%x: Go=%t, want %t", tag, hash, sig, got, want)
		}
		signal := 0
		if want || len(hash) == 0 {
			signal = 1
		}
		fmt.Fprintf(&input, "%d %d %d\n", len(hash), tag, signal)
		rows = append(rows, result{tag, fmt.Sprintf("%x", hash), fmt.Sprintf("%x", sig), want})
	}
	record(nil, 0, nil, nil, false)

	for _, curve := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		params := curve.Params()
		tag, width := params.BitSize, (params.BitSize+7)/8
		for _, seed := range []uint64{17, 103, 2027} {
			rng := rand.New(rand.NewPCG(seed, uint64(tag)))
			d := big.NewInt(int64(rng.Uint32()) + 1)
			key, err := ecdsa.ParseRawPrivateKey(curve, d.FillBytes(make([]byte, width)))
			if err != nil {
				log.Fatal(err)
			}
			digest := make([]byte, width)
			for i := range digest {
				digest[i] = byte(rng.Uint32())
			}
			wire, err := ecdsa.SignASN1(nil, key, digest)
			if err != nil {
				log.Fatal(err)
			}
			if seed == 17 {
				copyParams := *params
				legacyKey := key.PublicKey
				legacyCurve := &observedCurve{Curve: curve, params: &copyParams}
				legacyKey.Curve = legacyCurve
				record(&legacyKey, 0, digest, wire, true)
				record(&legacyKey, 0, digest, nil, false)
				if legacyCurve.baseMultCalls != 1 {
					log.Fatalf("P-%d copied Params: ScalarBaseMult called %d times, want one", tag, legacyCurve.baseMultCalls)
				}
				nativeKey := key.PublicKey
				nativeCurve := &observedCurve{Curve: curve, params: params}
				nativeKey.Curve = nativeCurve
				record(&nativeKey, tag, digest, wire, true)
				if nativeCurve.baseMultCalls != 0 {
					log.Fatalf("P-%d singleton Params: ScalarBaseMult called %d times, want zero", tag, nativeCurve.baseMultCalls)
				}
				invalidKey := key.PublicKey
				invalidKey.X = big.NewInt(-1)
				record(&invalidKey, tag, digest, wire, false)
			}
			for i := range 4200 {
				switch i % 6 {
				case 0:
					record(&key.PublicKey, tag, digest, wire, true)
				case 1:
					tampered := bytes.Clone(digest)
					bit := rng.IntN(tag)
					tampered[bit/8] ^= 0x80 >> (bit % 8)
					record(&key.PublicKey, tag, tampered, wire, false)
				case 2:
					record(nil, tag, []byte{}, wire, false)
				case 3:
					record(&key.PublicKey, tag, digest, wire[:rng.IntN(len(wire))], false)
				case 4:
					trailing := append(bytes.Clone(wire), byte(rng.Uint32()))
					record(&key.PublicKey, tag, digest, trailing, false)
				case 5:
					wrongTag := bytes.Clone(wire)
					wrongTag[0] = byte(rng.IntN(16))
					record(&key.PublicKey, tag, digest, wrongTag, false)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-verify-asn1", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != strconv.FormatBool(row.want) {
			log.Fatalf("curve=%d hash=%s sig=%s: Lean=%q, want %t", row.curve, row.hash, row.sig, got, row.want)
		}
	}
	fmt.Printf("%d ECDSA VerifyASN1 cases matched in Go and Lean\n", len(rows))
}
