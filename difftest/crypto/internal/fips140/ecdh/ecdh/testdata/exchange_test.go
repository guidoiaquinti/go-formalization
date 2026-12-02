package ecdh

import (
	"bytes"
	"crypto/internal/fips140/nistec"
	"testing"
)

func TestGoLeanExchange(t *testing.T) {
	curve := P256()
	one := make([]byte, 32)
	one[31] = 1
	key, err := NewPrivateKey(curve, one)
	if err != nil {
		t.Fatal(err)
	}
	for profile := range 7 {
		selected := *curve
		local, peer := *key, key.pub
		var want []byte
		var wantError string
		switch profile {
		case 0:
			selected.curve = p384
			local.pub.q = []byte{0}
			wantError = "crypto/ecdh: mismatched curves"
		case 1:
			peer.curve = p384
			local.pub.q = []byte{0}
			wantError = "crypto/ecdh: mismatched curves"
		case 2:
			local.pub.q = []byte{0}
			peer.q = nil
			wantError = "crypto/ecdh: public key is the identity element"
		case 3:
			peer.q = []byte{4}
			_, err = curve.newPoint().SetBytes(peer.q)
		case 4:
			local.d = nil
			p, parseErr := curve.newPoint().SetBytes(peer.q)
			if parseErr != nil {
				t.Fatal(parseErr)
			}
			_, err = p.ScalarMult(p, local.d)
		case 5:
			peer.q = []byte{0}
			_, err = curve.newPoint().BytesX()
		case 6:
			// A scalar of one leaves the peer point unchanged.
			want = peer.q[1:33]
		}
		if profile >= 3 && profile <= 5 {
			if err == nil {
				t.Fatalf("profile %d failed to reach delegate error", profile)
			}
			wantError = err.Error()
		}
		calls := 0
		selected.newPoint = func() *nistec.P256Point {
			calls++
			return curve.newPoint()
		}
		got, gotErr := ecdh(&selected, &local, &peer)
		if (profile < 3 && calls != 0) || (profile >= 3 && calls != 1) {
			t.Fatalf("profile %d: unexpected point constructor calls %d", profile, calls)
		}
		if wantError != "" {
			if got != nil || gotErr == nil || gotErr.Error() != wantError {
				t.Fatalf("profile %d: got %x, %v, want %q", profile, got, gotErr, wantError)
			}
		} else if gotErr != nil || !bytes.Equal(got, want) {
			t.Fatalf("profile %d: got %x, %v, want %x", profile, got, gotErr, want)
		}
	}
}
