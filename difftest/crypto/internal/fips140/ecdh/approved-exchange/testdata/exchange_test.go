package ecdh

import (
	"bytes"
	"crypto/internal/fips140"
	"crypto/internal/fips140/nistec"
	"runtime"
	"testing"
)

func invokeApprovedExchange(c *Curve[*nistec.P256Point], key *PrivateKey, peer *PublicKey) (secret []byte, err error, raised any) {
	defer func() { raised = recover() }()
	secret, err = ECDH(c, key, peer)
	return
}

func TestGoLeanApprovedExchange(t *testing.T) {
	curve := P256()
	scalar := make([]byte, 32)
	scalar[31] = 1
	key, err := NewPrivateKey(curve, scalar)
	if err != nil {
		t.Fatal(err)
	}
	defer fips140.ResetServiceIndicator()
	for prior := range 3 {
		for outcome := range 3 {
			fips140.ResetServiceIndicator()
			switch prior {
			case 1:
				fips140.RecordApproved()
			case 2:
				fips140.RecordNonApproved()
			}
			selected := *curve
			peer := key.pub
			var local *PrivateKey = key
			var calls int
			selected.newPoint = func() *nistec.P256Point {
				calls++
				if fips140.ServiceIndicator() != (prior != 2) {
					t.Fatal("wrong indicator at delegate entry")
				}
				return curve.newPoint()
			}
			switch outcome {
			case 1:
				peer.curve = p384
			case 2:
				local = nil
			}
			secret, err, raised := invokeApprovedExchange(&selected, local, &peer)
			if fips140.ServiceIndicator() != (prior != 2) {
				t.Fatalf("prior %d outcome %d: wrong final indicator", prior, outcome)
			}
			switch outcome {
			case 0:
				if calls != 1 || raised != nil || err != nil || !bytes.Equal(secret, peer.q[1:33]) {
					t.Fatalf("success: got %x, %v, %v and %d calls", secret, err, raised, calls)
				}
			case 1:
				if calls != 0 || raised != nil || secret != nil || err == nil || err.Error() != "crypto/ecdh: mismatched curves" {
					t.Fatalf("mismatch: got %x, %v, %v and %d calls", secret, err, raised, calls)
				}
			case 2:
				if _, ok := raised.(runtime.Error); !ok || calls != 0 {
					t.Fatalf("panic: got %v and %d calls", raised, calls)
				}
			}
		}
	}
}
