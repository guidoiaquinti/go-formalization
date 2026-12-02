package gcm

import (
	"crypto/internal/fips140/aes"
	"math"
	"testing"
)

func TestGoLeanCounterNonceSize(t *testing.T) {
	profiles := []*GCMWithCounterNonce{
		nil,
		{},
		{
			g:           GCM{nonceSize: 24, tagSize: 12},
			prefixReady: true,
			prefix:      math.MaxUint32,
			startReady:  true,
			start:       1,
			next:        math.MaxUint64,
		},
	}
	xorProfiles := []*GCMWithXORCounterNonce{
		nil,
		{},
		{
			g:      GCM{nonceSize: 24, tagSize: 12},
			ready:  true,
			prefix: math.MaxUint32,
			mask:   math.MaxUint64,
			next:   math.MaxUint64,
		},
	}
	for _, size := range []int{16, 24, 32} {
		block, err := aes.New(make([]byte, size))
		if err != nil {
			t.Fatal(err)
		}
		receiver, err := NewGCMForSSH(block)
		if err != nil {
			t.Fatal(err)
		}
		profiles = append(profiles, receiver)
		xorReceiver, err := NewGCMForQUIC(block, make([]byte, 12))
		if err != nil {
			t.Fatal(err)
		}
		xorProfiles = append(xorProfiles, xorReceiver)
	}
	for i, receiver := range profiles {
		if got := receiver.NonceSize(); got != 12 {
			t.Fatalf("profile %d: NonceSize returned %d, want 12", i, got)
		}
		if got := receiver.Overhead(); got != 16 {
			t.Fatalf("profile %d: Overhead returned %d, want 16", i, got)
		}
	}
	for i, receiver := range xorProfiles {
		if got := receiver.NonceSize(); got != 12 {
			t.Fatalf("XOR-counter profile %d: NonceSize returned %d, want 12", i, got)
		}
		if got := receiver.Overhead(); got != 16 {
			t.Fatalf("XOR-counter profile %d: Overhead returned %d, want 16", i, got)
		}
	}
}
