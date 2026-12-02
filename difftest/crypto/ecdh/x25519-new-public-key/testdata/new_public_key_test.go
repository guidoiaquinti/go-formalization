package ecdh

import (
	"bytes"
	"crypto/fips140"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanX25519NewPublicKey(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_X25519_PUBLIC_KEYS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var keys [][]byte
	if err := gob.NewDecoder(f).Decode(&keys); err != nil {
		t.Fatal(err)
	}
	if len(keys) != 25505 {
		t.Fatalf("got %d profiles, want 25505", len(keys))
	}
	enforced := os.Getenv("GODEBUG") == "fips140=only"
	if fips140.Enforced() != enforced {
		t.Fatal("unexpected startup enforcement mode")
	}
	for _, curve := range []*x25519Curve{x25519, nil} {
		for i, key := range keys {
			original := bytes.Clone(key)
			result, err := curve.NewPublicKey(key)
			if !bytes.Equal(key, original) {
				t.Fatalf("profile %d: changed caller's input", i)
			}
			switch {
			case enforced:
				if result != nil || err == nil || err.Error() != "crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode" {
					t.Fatalf("profile %d: unexpected enforcement result: %v, %v", i, result, err)
				}
			case len(key) != 32:
				if result != nil || err == nil || err.Error() != "crypto/ecdh: invalid public key" {
					t.Fatalf("profile %d: unexpected length result: %v, %v", i, result, err)
				}
			default:
				if err != nil || result == nil || result.curve != curve || !bytes.Equal(result.publicKey, original) {
					t.Fatalf("profile %d: unexpected constructed key: %v, %v", i, result, err)
				}
				key[0] ^= 0xff
				preserved := bytes.Equal(result.publicKey, original)
				key[0] ^= 0xff
				if !preserved {
					t.Fatalf("profile %d: constructed key aliases caller's input", i)
				}
			}
			checkX25519PrivateKey(t, curve, enforced, i, key, original)
		}
	}
}

func checkX25519PrivateKey(t *testing.T, curve *x25519Curve, enforced bool, row int, key, original []byte) {
	t.Helper()
	result, err := curve.NewPrivateKey(key)
	if !bytes.Equal(key, original) {
		t.Fatalf("private profile %d: changed caller's input", row)
	}
	switch {
	case enforced:
		if result != nil || err == nil || err.Error() != "crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode" {
			t.Fatalf("private profile %d: unexpected enforcement result, err %v", row, err)
		}
	case len(key) != 32:
		if result != nil || err == nil || err.Error() != "crypto/ecdh: invalid private key size" {
			t.Fatalf("private profile %d: unexpected length result, err %v", row, err)
		}
	default:
		var expected [32]byte
		basepoint := [32]byte{9}
		x25519ScalarMult(expected[:], original, basepoint[:])
		if err != nil || result == nil || result.curve != curve || result.publicKey == nil ||
			result.publicKey.curve != curve || !bytes.Equal(result.privateKey, original) ||
			!bytes.Equal(result.publicKey.publicKey, expected[:]) {
			t.Fatalf("private profile %d: unexpected constructed key, err %v", row, err)
		}
		key[0] ^= 0xff
		preserved := bytes.Equal(result.privateKey, original) &&
			bytes.Equal(result.publicKey.publicKey, expected[:])
		key[0] ^= 0xff
		if !preserved {
			t.Fatalf("private profile %d: constructed key aliases caller's input", row)
		}
	}
}
