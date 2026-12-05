package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"fmt"
	"log"
	"math/big"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func nilReceiverPanic() (raised any) {
	defer func() { raised = recover() }()
	var priv *ecdsa.PrivateKey
	_ = priv.Public()
	return nil
}

func main() {
	if raised := nilReceiverPanic(); raised == nil {
		log.Fatal("nil receiver returned normally")
	} else if _, ok := raised.(runtime.Error); !ok {
		log.Fatalf("unexpected nil receiver panic: %v", raised)
	}

	var zero ecdsa.PrivateKey
	curve := elliptic.P256()
	populated := ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{Curve: curve, X: curve.Params().Gx, Y: curve.Params().Gy},
		D:         big.NewInt(1),
	}
	copied := populated
	owners := []*ecdsa.PrivateKey{&zero, &populated, &copied}
	seen := make(map[*ecdsa.PublicKey]bool, len(owners))
	expected := []string{"panic"}
	for id, priv := range owners {
		got, ok := priv.Public().(*ecdsa.PublicKey)
		if !ok || got != &priv.PublicKey || priv.Public() != got || seen[got] {
			log.Fatalf("receiver %d: unexpected interface type or embedded address", id)
		}
		seen[got] = true
		point := big.NewInt(int64(id + 100))
		got.X = point
		if priv.X != point {
			log.Fatalf("receiver %d: write through returned pointer was lost", id)
		}
		priv.PublicKey = ecdsa.PublicKey{Y: point}
		if got.X != nil || got.Y != point {
			log.Fatalf("receiver %d: pointer did not observe field reassignment", id)
		}
		expected = append(expected, fmt.Sprintf("embedded ECDSA pointer %d", id))
	}
	for i, got := range check.LeanRows("godiff-ecdsa-private-key-public", len(expected), strings.NewReader("-1\n0\n1\n2\n")) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean ECDSA public accessor profiles matched\n", len(expected))
}
