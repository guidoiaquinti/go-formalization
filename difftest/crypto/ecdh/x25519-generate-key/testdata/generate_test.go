package ecdh

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strconv"
	"testing"
)

var injectedReadError = errors.New("injected error")

type keyReaderFixture struct {
	profile  int
	requests []int
	calls    int
}

func (r *keyReaderFixture) Read(p []byte) (int, error) {
	r.calls++
	// CustomReader can make an optional preliminary one-byte read.
	if len(p) == 1 {
		p[0] = 0x5a
		return 1, nil
	}
	r.requests = append(r.requests, len(p))
	for i := range p {
		p[i] = 0x5a
	}
	switch r.profile {
	case 0:
		return 0, io.EOF
	case 1:
		return 1, io.EOF
	case 2:
		return 0, injectedReadError
	case 3:
		return 1, injectedReadError
	case 4:
		return len(p), injectedReadError
	case 5:
		return min(16, len(p)), nil
	default:
		return len(p), nil
	}
}

func TestGoLeanX25519GenerateKey(t *testing.T) {
	mode := os.Getenv("GODEBUG")
	enforced := mode == "fips140=only"
	for custom := range 2 {
		t.Run(strconv.Itoa(custom), func(t *testing.T) {
			t.Setenv("GODEBUG", mode+",cryptocustomrand="+strconv.Itoa(custom))
			for _, receiver := range []*x25519Curve{x25519, nil} {
				for profile, readErr := range []error{io.EOF, io.ErrUnexpectedEOF, injectedReadError, injectedReadError, nil, nil, nil} {
					reader := &keyReaderFixture{profile: profile}
					key, err := receiver.GenerateKey(reader)
					if enforced {
						if key != nil || err == nil || err.Error() != "crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode" || reader.calls != 0 {
							t.Fatalf("profile %d: strict policy failed, err %v, %d reads", profile, err, reader.calls)
						}
						continue
					}
					if custom == 0 {
						if reader.calls != 0 {
							t.Fatalf("profile %d: default mode used caller's reader", profile)
						}
						readErr = nil
					} else {
						wantRequests := []int{32}
						if profile == 5 {
							wantRequests = append(wantRequests, 16)
						}
						if len(reader.requests) != len(wantRequests) {
							t.Fatalf("profile %d: read requests %v, want %v", profile, reader.requests, wantRequests)
						}
						for i, size := range wantRequests {
							if reader.requests[i] != size {
								t.Fatalf("profile %d: read requests %v, want %v", profile, reader.requests, wantRequests)
							}
						}
					}
					if readErr != nil {
						if key != nil || err != readErr {
							t.Fatalf("profile %d: got err %v, want %v", profile, err, readErr)
						}
						continue
					}
					if err != nil || key == nil || key.curve != receiver || len(key.privateKey) != 32 ||
						key.publicKey == nil || key.publicKey.curve != receiver {
						t.Fatalf("profile %d: unexpected key or error %v", profile, err)
					}
					if custom == 1 && !bytes.Equal(key.privateKey, bytes.Repeat([]byte{0x5a}, 32)) {
						t.Fatalf("profile %d: caller's bytes were not used", profile)
					}
					want, err := receiver.NewPrivateKey(key.privateKey)
					if err != nil || !bytes.Equal(key.publicKey.publicKey, want.publicKey.publicKey) {
						t.Fatalf("profile %d: incorrect public key derivation", profile)
					}
				}
			}
		})
	}
}
