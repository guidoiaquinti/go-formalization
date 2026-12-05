package ecdsa

import (
	"runtime"
	"testing"
)

func TestGoLeanPrivateKeyPublicKey(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		defer func() {
			if raised := recover(); raised == nil {
				t.Fatal("expected panic")
			} else if _, ok := raised.(runtime.Error); !ok {
				t.Fatalf("unexpected panic: %v", raised)
			}
		}()
		var key *PrivateKey
		_ = key.PublicKey()
	})
	var zero PrivateKey
	populated := PrivateKey{pub: PublicKey{curve: "P-256", q: []byte{4, 1, 2}}, d: []byte{1}}
	copied := populated
	for i, key := range []*PrivateKey{&zero, &populated, &copied} {
		got := key.PublicKey()
		if got != &key.pub || key.PublicKey() != got {
			t.Fatalf("owner %d: did not return the stable embedded address", i)
		}
		const modifiedCurve = "test-marker"
		got.curve = modifiedCurve
		if key.pub.curve != modifiedCurve {
			t.Fatalf("owner %d: mutation did not reach the embedded value", i)
		}
		key.pub = PublicKey{q: []byte{42}}
		if len(got.q) != 1 || got.q[0] != 42 || got.curve != "" {
			t.Fatalf("owner %d: pointer did not observe field reassignment", i)
		}
	}
	if populated.PublicKey() == copied.PublicKey() {
		t.Fatal("copied receiver returned the original embedded address")
	}
}
