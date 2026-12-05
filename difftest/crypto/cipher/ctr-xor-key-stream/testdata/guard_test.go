package cipher

import (
	"crypto/internal/fips140/aes"
	"testing"
)

func TestGoLeanGenericCTRAESGuard(t *testing.T) {
	block, err := aes.New(make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	s := &ctr{b: block}
	defer func() {
		if got := recover(); got != "crypto/cipher: internal error: generic CTR used with AES" {
			t.Fatalf("unexpected AES guard: %v", got)
		}
	}()
	s.XORKeyStream(nil, nil)
}
