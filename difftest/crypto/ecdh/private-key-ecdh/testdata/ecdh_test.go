package ecdh

import (
	"bytes"
	"errors"
	"runtime"
	"testing"
)

type exchangeSpy struct {
	Curve
	exchange func(*PrivateKey, *PublicKey) ([]byte, error)
}

func (c *exchangeSpy) ecdh(local *PrivateKey, remote *PublicKey) ([]byte, error) {
	return c.exchange(local, remote)
}

func invokeExchange(local *PrivateKey, remote *PublicKey) (secret []byte, err error, raised any) {
	defer func() { raised = recover() }()
	secret, err = local.ECDH(remote)
	return
}

func TestGoLeanPrivateKeyECDH(t *testing.T) {
	delegateError := errors.New("delegate error")
	delegatePanic := new(int)
	for profile := range 8 {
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
			curve := new(exchangeSpy)
			other := new(exchangeSpy)
			local := &PrivateKey{curve: curve}
			remote := &PublicKey{curve: curve}
			switch profile {
			case 0:
				local, remote = nil, nil
			case 1:
				local = nil
			case 2:
				remote = nil
			case 3:
				remote.curve = other
			case 4:
				local.curve = nil
			case 5:
				remote.curve = nil
			case 6:
				local.curve, remote.curve = nil, nil
			}
			calls := 0
			curve.exchange = func(l *PrivateKey, r *PublicKey) ([]byte, error) {
				calls++
				if l != local || r != remote {
					t.Fatalf("profile %d: delegate received different key pointers", profile)
				}
				if mode == 4 {
					panic(delegatePanic)
				}
				return expected.secret, expected.err
			}
			secret, err, raised := invokeExchange(local, remote)
			switch profile {
			case 3, 4, 5:
				if calls != 0 || secret != nil || raised != nil || err == nil ||
					err.Error() != "crypto/ecdh: private key and public key curves do not match" {
					t.Fatalf("profile %d: wrong mismatch outcome: %x %v %v, %d calls", profile, secret, err, raised, calls)
				}
			case 7:
				if calls != 1 {
					t.Fatalf("delegate called %d times, want one", calls)
				}
				if mode == 4 {
					if raised != delegatePanic {
						t.Fatalf("delegate panic changed: %v", raised)
					}
				} else if raised != nil || err != expected.err || !bytes.Equal(secret, expected.secret) ||
					(secret == nil) != (expected.secret == nil) {
					t.Fatalf("mode %d: delegate result changed: %x %v %v", mode, secret, err, raised)
				} else if len(secret) != 0 && &secret[0] != &expected.secret[0] {
					t.Fatal("returned secret was copied")
				}
			default:
				if _, ok := raised.(runtime.Error); !ok || calls != 0 {
					t.Fatalf("profile %d: expected runtime panic before delegation, got %v, %d calls", profile, raised, calls)
				}
			}
		}
	}
}
