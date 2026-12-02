package ecdh

import "testing"

func TestGoLeanX25519String(t *testing.T) {
	first, second := X25519(), X25519()
	if first != x25519 || second != first {
		t.Fatalf("X25519 calls returned %p and %p, want package singleton %p", first, second, x25519)
	}
	singleton, ok := first.(*x25519Curve)
	if !ok || singleton == nil {
		t.Fatalf("unexpected X25519 receiver %T", X25519())
	}
	for _, profile := range []struct {
		name  string
		curve *x25519Curve
	}{
		{"nil", nil},
		{"zero", new(x25519Curve)},
		{"singleton", singleton},
	} {
		if got := profile.curve.String(); got != "X25519" {
			t.Errorf("%s receiver: got %q, want X25519", profile.name, got)
		}
	}
}
