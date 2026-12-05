package main

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"math/big"
	mathrand "math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const (
	missingHash = "ecdsa: Sign must be called with a hash, not with crypto.Hash(0)"
	wrongLength = "ecdsa: hash length does not match hash function"
	missingOpts = "ecdsa: Sign called with nil random and nil opts"
	emptyHash   = "ecdsa: hash cannot be empty"
)

type observedOpts struct {
	hash  crypto.Hash
	calls int
}

func (opts *observedOpts) HashFunc() crypto.Hash {
	opts.calls++
	return opts.hash
}

type result struct {
	profile string
	want    string
}

func main() {
	var input strings.Builder
	var rows []result
	record := func(key *ecdsa.PrivateKey, bits int, digest []byte, random bool, hashSize, calls int, want string) {
		var reader io.Reader
		randomTag := 0
		if random {
			reader = rand.Reader
			randomTag = 1
		}
		var opts crypto.SignerOpts
		var observed observedOpts
		if hashSize >= 0 {
			if hashSize > 0 {
				observed.hash = crypto.SHA256
			}
			opts = &observed
		}
		raw, err := key.Sign(reader, digest, opts)
		profile := fmt.Sprintf("curve=%d random=%t hashSize=%d digest=%x", bits, random, hashSize, digest)
		if observed.calls != calls {
			log.Fatalf("%s: HashFunc calls=%d, want %d", profile, observed.calls, calls)
		}
		switch want {
		case "deterministic", "randomized":
			if err != nil || !ecdsa.VerifyASN1(&key.PublicKey, digest, raw) {
				log.Fatalf("%s: signature %x failed verification: %v", profile, raw, err)
			}
			if want == "deterministic" {
				next, err := key.Sign(nil, digest, crypto.SHA256)
				if err != nil || !bytes.Equal(raw, next) {
					log.Fatalf("%s: repeated deterministic signature %x differs from %x: %v", profile, next, raw, err)
				}
			}
		default:
			if raw != nil || err == nil || err.Error() != want {
				log.Fatalf("%s: Go=(%x, %v), want nil and %q", profile, raw, err, want)
			}
		}
		deterministicStatus, randomizedStatus := 0, 0
		if hashSize < 0 {
			deterministicStatus = 1
		}
		if len(digest) == 0 {
			randomizedStatus = 2
		}
		fmt.Fprintf(&input, "%d %d %d %d %d\n", len(digest), randomTag, hashSize, deterministicStatus, randomizedStatus)
		rows = append(rows, result{profile, want})
	}
	record(nil, 0, nil, false, 0, 1, missingHash)
	record(nil, 0, nil, true, 0, 1, missingHash)
	record(nil, 0, nil, false, -1, 0, missingOpts)
	record(nil, 0, nil, true, -1, 0, emptyHash)
	for _, curve := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		bits := curve.Params().BitSize
		width := (bits + 7) / 8
		for _, seed := range []uint64{17, 103, 2027} {
			rng := mathrand.New(mathrand.NewPCG(seed, uint64(bits)))
			d := big.NewInt(int64(rng.Uint32()) + 1)
			key, err := ecdsa.ParseRawPrivateKey(curve, d.FillBytes(make([]byte, width)))
			if err != nil {
				log.Fatal(err)
			}
			for i := range 4200 {
				raw := [8]byte{}
				for j := range raw {
					raw[j] = byte(rng.Uint32())
				}
				digest := sha256.Sum256(raw[:])
				switch i % 12 {
				case 0:
					record(key, bits, digest[:], false, sha256.Size, 2, "deterministic")
				case 1:
					record(key, bits, digest[:], true, sha256.Size, 1, "randomized")
				case 2:
					record(key, bits, digest[:i%29+1], true, -1, 0, "randomized")
				case 3, 4, 5:
					record(nil, bits, digest[:i%29+1], false, sha256.Size, 1, wrongLength)
				case 6, 7:
					record(nil, bits, digest[:i%29+1], true, sha256.Size, 1, wrongLength)
				case 8, 9:
					record(nil, bits, digest[:], i%2 == 0, 0, 1, missingHash)
				case 10:
					record(nil, bits, digest[:], false, -1, 0, missingOpts)
				case 11:
					record(nil, bits, digest[:0], true, -1, 0, emptyHash)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-crypto-ecdsa-private-key-sign", len(rows), strings.NewReader(input.String())) {
		row := rows[i]
		if got != row.want {
			log.Fatalf("%s: Lean=%q, want %q", row.profile, got, row.want)
		}
	}
	fmt.Printf("%d ECDSA PrivateKey.Sign cases matched in Go and Lean\n", len(rows))
}
