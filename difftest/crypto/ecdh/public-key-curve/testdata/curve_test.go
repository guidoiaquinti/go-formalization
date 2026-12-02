package ecdh

import (
	"runtime"
	"testing"
)

func accessorPanic[T any](method func() T) (raised any) {
	defer func() { raised = recover() }()
	_ = method()
	return nil
}

func checkNilCurve(t *testing.T, name string, method func() Curve) {
	t.Helper()
	if raised := accessorPanic(method); raised == nil {
		t.Fatalf("nil %s key receiver did not panic", name)
	} else if _, ok := raised.(runtime.Error); !ok {
		t.Fatalf("nil %s key panic was %T, want runtime.Error", name, raised)
	}
}

func TestGoLeanPublicKeyCurve(t *testing.T) {
	t.Run("stored public key", checkStoredPublicKey)
	var public *PublicKey
	var private *PrivateKey
	checkNilCurve(t, "public", public.Curve)
	checkNilCurve(t, "private", private.Curve)
	var nilNist *nistCurve
	var nilX25519 *x25519Curve
	duplicateName := &nistCurve{name: "P-256"}
	for i, curve := range []Curve{nil, nilNist, nilX25519, P256(), P384(), P521(), X25519(), duplicateName} {
		public := &PublicKey{curve: curve}
		private := &PrivateKey{curve: curve}
		if got := public.Curve(); got != curve {
			t.Fatalf("public profile %d: got %T %p, want %T %p", i, got, got, curve, curve)
		}
		if got := private.Curve(); got != curve {
			t.Fatalf("private profile %d: got %T %p, want %T %p", i, got, got, curve, curve)
		}
	}
}

func checkStoredPublicKey(t *testing.T) {
	var nilKey *PrivateKey
	for _, profile := range []struct {
		name       string
		panicValue any
	}{
		{"PublicKey", accessorPanic(nilKey.PublicKey)},
		{"Public", accessorPanic(nilKey.Public)},
	} {
		if _, ok := profile.panicValue.(runtime.Error); !ok {
			t.Fatalf("nil receiver %s panic was %T, want runtime.Error", profile.name, profile.panicValue)
		}
	}

	scalar := make([]byte, 32)
	scalar[31] = 1
	constructed, err := P256().NewPrivateKey(scalar)
	if err != nil {
		t.Fatal(err)
	}
	first := &PublicKey{}
	second := &PublicKey{}
	if constructed.publicKey == nil {
		t.Fatal("constructed key has no stored public key")
	}
	for i, key := range []*PrivateKey{{}, {publicKey: first}, {publicKey: second}, constructed} {
		got, again := key.PublicKey(), key.PublicKey()
		if got != key.publicKey || again != got {
			t.Fatalf("profile %d: got pointers %p and %p, want %p", i, got, again, key.publicKey)
		}
		boxed := key.Public()
		pointer, ok := boxed.(*PublicKey)
		if !ok || pointer != key.publicKey || key.Public() != boxed {
			t.Fatalf("profile %d: Public returned %T %v, want interface containing %p", i, boxed, boxed, key.publicKey)
		}
	}
}
