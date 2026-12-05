package main

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"runtime"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func equal(a *ecdsa.PrivateKey, b crypto.PrivateKey) (result bool, raised any) {
	defer func() { raised = recover() }()
	return a.Equal(b), nil
}

func main() {
	var wire bytes.Buffer
	var expected []string
	pub := ecdsa.PublicKey{Curve: elliptic.P256(), X: big.NewInt(1), Y: big.NewInt(2)}
	record := func(profile int, a, b *big.Int) {
		left := &ecdsa.PrivateKey{PublicKey: pub, D: a}
		right := &ecdsa.PrivateKey{PublicKey: pub, D: b}
		right.X = big.NewInt(-1)
		if profile == 2 || profile == 3 {
			right.Curve = elliptic.P384()
		}
		if profile == 3 || profile == 4 {
			left.D = nil
		}
		if profile == 5 {
			right.D = nil
		}
		var other crypto.PrivateKey = right
		if profile == 0 {
			other = &pub
		}
		result, raised := equal(left, other)
		want := profile == 1 && a.CmpAbs(b) == 0
		if profile == 4 || profile == 5 {
			if _, ok := raised.(runtime.Error); !ok {
				log.Fatalf("profile %d: wanted runtime panic, got %v", profile, raised)
			}
			expected = append(expected, "panic")
		} else {
			if raised != nil || want != result {
				log.Fatalf("profile %d scalars %s/%s: got %t and %v, want %t", profile, a, b, result, raised, want)
			}
			expected = append(expected, strconv.FormatBool(want))
		}
		fmt.Fprintln(&wire, profile, a, b)
	}
	for profile := range 6 {
		record(profile, big.NewInt(0), big.NewInt(0))
		record(profile, big.NewInt(-1), big.NewInt(1))
		record(profile, big.NewInt(1), big.NewInt(2))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var raw [32]byte
			random.Read(raw[:])
			a := new(big.Int).SetBytes(raw[:])
			b := new(big.Int).Neg(a)
			if (i/6)%2 == 0 {
				b.Sub(b, big.NewInt(1))
			}
			record(i%6, a, b)
		}
	}
	for i, got := range check.LeanRows("godiff-ecdsa-private-key-equal", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean ECDSA private-key equality profiles matched\n", len(expected))
}
