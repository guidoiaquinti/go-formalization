package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/asn1"
	"fmt"
	"log"
	"math/big"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type signature struct{ R, S *big.Int }

type result struct {
	curve int
	hash  string
	r, s  string
	want  bool
}

func main() {
	var input strings.Builder
	var rows []result
	record := func(pub *ecdsa.PublicKey, hash []byte, r, s *big.Int, want bool) {
		bits := 0
		if pub != nil {
			bits = pub.Curve.Params().BitSize
		}
		if got := ecdsa.Verify(pub, hash, r, s); got != want {
			log.Fatalf("curve=%d hash=%x r=%s s=%s: Go=%t, want %t", bits, hash, r, s, got, want)
		}
		flag := 0
		switch {
		case r.Sign() <= 0 || s.Sign() <= 0:
			// A sentinel callback would accept if the model reached it.
			flag = 2
		case want:
			flag = 1
		}
		fmt.Fprintf(&input, "%s %s %d", r, s, flag)
		if r.Sign() > 0 && s.Sign() > 0 {
			wire, err := asn1.Marshal(signature{r, s})
			if err != nil {
				log.Fatal(err)
			}
			if got := ecdsa.VerifyASN1(pub, hash, wire); got != want {
				log.Fatalf("curve=%d hash=%x DER=%x: VerifyASN1=%t, want %t", bits, hash, wire, got, want)
			}
			for _, b := range wire {
				fmt.Fprint(&input, " ", b)
			}
		}
		input.WriteByte('\n')
		rows = append(rows, result{bits, fmt.Sprintf("%x", hash), r.String(), s.String(), want})
	}
	zero, one, negative := new(big.Int), big.NewInt(1), big.NewInt(-1)
	for _, values := range []signature{{zero, one}, {one, zero}, {negative, one}, {one, negative}} {
		record(nil, nil, values.R, values.S, false)
	}

	for _, curve := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		params := curve.Params()
		width := (params.BitSize + 7) / 8
		for _, seed := range []uint64{17, 103, 2027} {
			rng := rand.New(rand.NewPCG(seed, uint64(params.BitSize)))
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
			var valid signature
			if rest, err := asn1.Unmarshal(wire, &valid); err != nil || len(rest) != 0 {
				log.Fatalf("invalid signature fixture %x: %v", wire, err)
			}
			for i := range 4200 {
				delta := big.NewInt(int64(rng.Uint32()) + 1)
				switch i % 6 {
				case 0:
					record(&key.PublicKey, digest, valid.R, valid.S, true)
				case 1:
					tampered := append([]byte(nil), digest...)
					// Skip unused low bits of the final byte on P-521.
					bit := rng.IntN(params.BitSize)
					tampered[bit/8] ^= 0x80 >> (bit % 8)
					record(&key.PublicKey, tampered, valid.R, valid.S, false)
				case 2:
					record(nil, digest, new(big.Int).Neg(delta), valid.S, false)
				case 3:
					record(nil, digest, valid.R, new(big.Int).Neg(delta), false)
				case 4:
					record(&key.PublicKey, digest, new(big.Int).Add(params.N, delta), valid.S, false)
				case 5:
					record(&key.PublicKey, digest, valid.R, new(big.Int).Add(params.N, delta), false)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-verify", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != strconv.FormatBool(row.want) {
			log.Fatalf("curve=%d hash=%s r=%s s=%s: Lean=%q, want %t", row.curve, row.hash, row.r, row.s, got, row.want)
		}
	}
	fmt.Printf("%d ECDSA Verify cases matched in Go and Lean\n", len(rows))
}
