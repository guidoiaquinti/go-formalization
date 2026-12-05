package ecdsa

import (
	"crypto/elliptic"
	"fmt"
	"math/big"
	"testing"
)

func TestGoLeanBoringKeys(t *testing.T) {
	curve := elliptic.P256()
	pub := PublicKey{Curve: curve, X: curve.Params().Gx, Y: curve.Params().Gy}
	for i, key := range []*PublicKey{nil, {}, &pub} {
		t.Run(fmt.Sprintf("public/%d", i), func(t *testing.T) {
			checkBoringStubPanic(t, func() { _, _ = boringPublicKey(key) })
		})
	}
	for i, key := range []*PrivateKey{nil, {}, {PublicKey: pub, D: big.NewInt(1)}} {
		t.Run(fmt.Sprintf("private/%d", i), func(t *testing.T) {
			checkBoringStubPanic(t, func() { _, _ = boringPrivateKey(key) })
		})
	}
}

func checkBoringStubPanic(t *testing.T, call func()) {
	t.Helper()
	defer func() {
		if raised := recover(); raised != "boringcrypto: not available" {
			t.Fatalf("got panic %v, want the non-BoringCrypto stub panic", raised)
		}
	}()
	call()
}
