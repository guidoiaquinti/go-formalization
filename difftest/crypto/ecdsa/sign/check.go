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
	profile, want string
}

type signature struct{ R, S *big.Int }

func main() {
	var input strings.Builder
	var rows []result
	appendRow := func(status int, wire []byte, profile, want string) {
		fmt.Fprint(&input, status)
		for _, b := range wire {
			fmt.Fprint(&input, " ", b)
		}
		input.WriteByte('\n')
		rows = append(rows, result{profile, want})
	}
	errors := []string{"", "ecdsa: hash cannot be empty", "negative coordinate",
		"ecdsa: private key scalar is zero or negative", "input overflows the modulus"}
	record := func(key *ecdsa.PrivateKey, bits, status int, digest []byte) {
		r, s, err := ecdsa.Sign(rand.Reader, key, digest)
		profile := fmt.Sprintf("curve=%d status=%d digest=%x", bits, status, digest)
		want := errors[status]
		var wire []byte
		if status != 0 {
			if r != nil || s != nil || err == nil || err.Error() != want {
				log.Fatalf("%s: Go=(%v, %v, %v), want nil components and %q", profile, r, s, err, want)
			}
		} else {
			n := key.Params().N
			if r == nil || s == nil || err != nil || r.Sign() <= 0 || s.Sign() <= 0 || r.Cmp(n) >= 0 || s.Cmp(n) >= 0 {
				log.Fatalf("%s: Go=(%v, %v, %v), want sig components in [1, order)", profile, r, s, err)
			}
			wire, err = asn1.Marshal(signature{r, s})
			if err != nil || !ecdsa.VerifyASN1(&key.PublicKey, digest, wire) {
				log.Fatalf("%s: signature %x failed verification: %v", profile, wire, err)
			}
			want = r.String() + " " + s.String()
		}
		appendRow(status, wire, profile, want)
	}
	record(nil, 0, 1, nil)
	one, minusOne := big.NewInt(1), big.NewInt(-1)
	for _, curve := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		params := curve.Params()
		bits, width := params.BitSize, (params.BitSize+7)/8
		for _, seed := range []uint64{17, 103, 2027} {
			rng := mathrand.New(mathrand.NewPCG(seed, uint64(bits)))
			d := big.NewInt(int64(rng.Uint32()) + 1)
			key, err := ecdsa.ParseRawPrivateKey(curve, d.FillBytes(make([]byte, width)))
			if err != nil {
				log.Fatal(err)
			}
			wide := new(big.Int).Lsh(one, uint(bits))
			for i := range 4200 {
				digest := make([]byte, 1+rng.IntN(width+4))
				for j := range digest {
					digest[j] = byte(rng.Uint32())
				}
				bad := *key
				switch i % 6 {
				case 0:
					record(key, bits, 0, digest)
				case 1:
					record(nil, bits, 1, digest[:0])
				case 2:
					bad.X, bad.D = minusOne, wide
					record(&bad, bits, 2, digest)
				case 3:
					bad.D = new(big.Int)
					record(&bad, bits, 3, digest)
				case 4:
					bad.D = minusOne
					record(&bad, bits, 3, digest)
				case 5:
					bad.D = params.N
					record(&bad, bits, 4, digest)
				}
			}
		}
	}
	negative, err := asn1.Marshal(signature{minusOne, one})
	if err != nil {
		log.Fatal(err)
	}
	appendRow(0, negative, "synthetic signed DER", "-1 1")
	appendRow(0, append(negative, 0), "synthetic trailing byte", "invalid ASN.1 from SignASN1")
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-sign", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want {
			log.Fatalf("%s: Lean=%q, want %q", row.profile, got, row.want)
		}
	}
	fmt.Printf("%d ECDSA Sign cases matched in Go and Lean; two extra Lean decoder cases passed\n", len(rows)-2)
}
