package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/asn1"
	"fmt"
	"log"
	"math/big"
	mathrand "math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type result struct {
	curve, status int
	digest        string
	want          string
}

type observedCurve struct {
	elliptic.Curve
	params        *elliptic.CurveParams
	baseMultCalls int
}

func (c *observedCurve) Params() *elliptic.CurveParams { return c.params }

func (c *observedCurve) ScalarBaseMult(scalar []byte) (*big.Int, *big.Int) {
	c.baseMultCalls++
	return c.Curve.ScalarBaseMult(scalar)
}

func main() {
	var input strings.Builder
	var rows []result
	errorStatus := []string{"signed", "negative coordinate", "overflowing coordinate",
		"ecdsa: private key scalar is zero or negative", "ecdsa: private key scalar too large",
		"input overflows the modulus"}
	record := func(key *ecdsa.PrivateKey, tag, status int, digest []byte) {
		want := errorStatus[status]
		if len(digest) == 0 {
			want = "ecdsa: hash cannot be empty"
		}
		raw, err := ecdsa.SignASN1(rand.Reader, key, digest)
		if want != "signed" {
			if raw != nil || err == nil || err.Error() != want {
				log.Fatalf("curve=%d profile=%d hash=%x: Go=(%x, %v), want nil and %q", tag, status, digest, raw, err, want)
			}
		} else {
			if err != nil {
				log.Fatalf("curve=%d hash=%x: %v", tag, digest, err)
			}
			var sig struct{ R, S *big.Int }
			rest, err := asn1.Unmarshal(raw, &sig)
			order := key.Params().N
			if err != nil || len(rest) != 0 || sig.R == nil || sig.S == nil || sig.R.Sign() <= 0 ||
				sig.S.Sign() <= 0 || sig.R.Cmp(order) >= 0 || sig.S.Cmp(order) >= 0 ||
				!ecdsa.VerifyASN1(&key.PublicKey, digest, raw) {
				log.Fatalf("curve=%d hash=%x: signature %x failed the DER, order, or verification check", tag, digest, raw)
			}
		}
		fmt.Fprintf(&input, "%d %d %d\n", len(digest), tag, status)
		rows = append(rows, result{tag, status, fmt.Sprintf("%x", digest), want})
	}
	record(nil, 0, 0, nil)
	one, minusOne := big.NewInt(1), big.NewInt(-1)
	for _, curve := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		params := curve.Params()
		tag, width := params.BitSize, (params.BitSize+7)/8
		for _, seed := range []uint64{17, 103, 2027} {
			rng := mathrand.New(mathrand.NewPCG(seed, uint64(tag)))
			d := big.NewInt(int64(rng.Uint32()) + 1)
			key, err := ecdsa.ParseRawPrivateKey(curve, d.FillBytes(make([]byte, width)))
			if err != nil {
				log.Fatal(err)
			}
			if seed == 17 {
				copyParams := *params
				legacyKey := *key
				legacyCurve := &observedCurve{Curve: curve, params: &copyParams}
				legacyKey.Curve = legacyCurve
				record(&legacyKey, 0, 0, []byte{17})
				// Successful legacy signing and verification each use the wrapper.
				if legacyCurve.baseMultCalls < 2 {
					log.Fatalf("curve=%d copied Params: ScalarBaseMult called %d times, want at least two", tag, legacyCurve.baseMultCalls)
				}
				nativeKey := *key
				nativeCurve := &observedCurve{Curve: curve, params: params}
				nativeKey.Curve = nativeCurve
				record(&nativeKey, tag, 0, []byte{17})
				if nativeCurve.baseMultCalls != 0 {
					log.Fatalf("curve=%d singleton Params: ScalarBaseMult called %d times, want zero", tag, nativeCurve.baseMultCalls)
				}
			}
			over := new(big.Int).Lsh(one, uint(tag))
			for i := range 4200 {
				digest := make([]byte, 1+rng.IntN(width+4))
				for j := range digest {
					digest[j] = byte(rng.Uint32())
				}
				bad := *key
				switch i % 8 {
				case 0:
					record(key, tag, 0, digest)
				case 1:
					record(nil, tag, 0, digest[:0])
				case 2:
					bad.X, bad.D = minusOne, over
					record(&bad, tag, 1, digest)
				case 3:
					bad.Y, bad.D = over, minusOne
					record(&bad, tag, 2, digest)
				case 4:
					bad.D = new(big.Int)
					record(&bad, tag, 3, digest)
				case 5:
					bad.D = minusOne
					record(&bad, tag, 3, digest)
				case 6:
					bad.D = over
					record(&bad, tag, 4, digest)
				case 7:
					bad.D = params.N
					record(&bad, tag, 5, digest)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-sign-asn1", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want {
			log.Fatalf("curve=%d profile=%d hash=%s: Lean=%q, want %q", row.curve, row.status, row.digest, got, row.want)
		}
	}
	fmt.Printf("%d ECDSA SignASN1 cases matched in Go and Lean\n", len(rows))
}
