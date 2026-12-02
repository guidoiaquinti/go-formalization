package ecdh

import (
	"bytes"
	"crypto/internal/boring"
	fipsecdh "crypto/internal/fips140/ecdh"
	"errors"
	"runtime"
	"testing"
)

func invokeNistExchange(c *nistCurve, local *PrivateKey, remote *PublicKey) (secret []byte, err error, raised any) {
	defer func() { raised = recover() }()
	secret, err = c.ecdh(local, remote)
	return
}

func TestGoLeanNistECDH(t *testing.T) {
	if boring.Enabled {
		t.Fatal("test requires the native backend")
	}
	private := new(fipsecdh.PrivateKey)
	public := new(fipsecdh.PublicKey)
	locals := []*PrivateKey{nil, {}, {fips: private}}
	remotes := []*PublicKey{nil, {}, {fips: public}}
	delegateError := errors.New("delegate error")
	delegatePanic := new(int)
	for receiver := range 3 {
		for li, local := range locals {
			for ri, remote := range remotes {
				for mode, expected := range []struct {
					secret []byte
					err    error
				}{
					{nil, nil},
					{[]byte{}, nil},
					{[]byte{0, 0xff}, nil},
					{[]byte{0x42}, delegateError},
					{nil, nil},
				} {
					calls := 0
					var c *nistCurve
					if receiver != 0 {
						c = new(nistCurve)
					}
					if receiver == 2 {
						c.sharedSecret = func(l *fipsecdh.PrivateKey, r *fipsecdh.PublicKey) ([]byte, error) {
							calls++
							if l != local.fips || r != remote.fips {
								t.Fatalf("profile %d/%d: delegate received different pointers", li, ri)
							}
							if mode == 4 {
								panic(delegatePanic)
							}
							return expected.secret, expected.err
						}
					}
					secret, err, raised := invokeNistExchange(c, local, remote)
					if receiver != 2 || local == nil || remote == nil {
						if _, ok := raised.(runtime.Error); !ok || calls != 0 {
							t.Fatalf("profile %d/%d/%d/%d: expected runtime panic, got %v and %d calls", receiver, li, ri, mode, raised, calls)
						}
						continue
					}
					if calls != 1 {
						t.Fatalf("delegate called %d times, want one", calls)
					}
					if mode == 4 {
						if raised != delegatePanic {
							t.Fatalf("delegate panic changed: %v", raised)
						}
						continue
					}
					if raised != nil || err != expected.err || !bytes.Equal(secret, expected.secret) ||
						(secret == nil) != (expected.secret == nil) || cap(secret) != cap(expected.secret) {
						t.Fatalf("mode %d: delegate result changed: %x %v %v", mode, secret, err, raised)
					}
					if len(secret) != 0 && &secret[0] != &expected.secret[0] {
						t.Fatal("returned secret was copied")
					}
				}
			}
		}
	}
}
