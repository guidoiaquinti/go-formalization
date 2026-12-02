package ecdh

import (
	"bytes"
	"crypto/internal/boring"
	fipsecdh "crypto/internal/fips140/ecdh"
	"crypto/internal/rand"
	"errors"
	"io"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanNistGenerateKey(t *testing.T) {
	if boring.Enabled {
		t.Fatal("test requires native mode")
	}
	mode := os.Getenv("GODEBUG")
	strict := mode == "fips140=only"
	scalar := make([]byte, 32)
	scalar[31] = 2
	privateKey, err := fipsecdh.NewPrivateKey(fipsecdh.P256(), scalar)
	if err != nil {
		t.Fatal(err)
	}
	publicKey := privateKey.PublicKey()
	injected := errors.New("injected error")
	for custom := range 2 {
		t.Run(strconv.Itoa(custom), func(t *testing.T) {
			t.Setenv("GODEBUG", mode+",cryptocustomrand="+strconv.Itoa(custom))
			for inputDefault := range 2 {
				for failure := range 2 {
					caller := bytes.NewReader([]byte{0x42, 0x43})
					var reader io.Reader = caller
					if inputDefault == 1 {
						reader = rand.Reader
					}
					useCaller := inputDefault == 0 && custom == 1
					var expectedReader io.Reader = rand.Reader
					if useCaller {
						expectedReader = caller
					}
					calls := 0
					curve := &nistCurve{
						generate: func(got io.Reader) (*fipsecdh.PrivateKey, error) {
							calls++
							if got != expectedReader {
								t.Fatalf("default=%d failure=%d: wrong reader (%T)", inputDefault, failure, got)
							}
							if failure == 1 {
								return privateKey, injected
							}
							return privateKey, nil
						},
					}
					key, err := curve.GenerateKey(reader)
					if !useCaller && caller.Len() != 2 {
						t.Fatal("system route read from the caller")
					}
					if strict && useCaller {
						if calls != 0 || key != nil || err == nil ||
							err.Error() != "crypto/ecdh: only crypto/rand.Reader is allowed in FIPS 140-only mode" {
							t.Fatalf("unexpected policy outcome: %d calls, key %v, error %v", calls, key, err)
						}
						continue
					}
					if calls != 1 {
						t.Fatalf("generate called %d times, want one", calls)
					}
					if failure == 1 {
						if key != nil || err != injected {
							t.Fatalf("expected unchanged error and nil key, got %v, %v", key, err)
						}
						continue
					}
					if err != nil || key == nil || key.curve != curve || key.fips != privateKey ||
						key.boring != nil || !bytes.Equal(key.privateKey, scalar) ||
						key.publicKey == nil || key.publicKey.curve != curve ||
						key.publicKey.fips != publicKey || key.publicKey.boring != nil ||
						!bytes.Equal(key.publicKey.publicKey, publicKey.Bytes()) {
						t.Fatalf("unexpected key assembly: %v, %v", key, err)
					}
				}
			}
		})
	}
}
