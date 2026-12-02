package gcm

import (
	"crypto/internal/fips140/aes"
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func checkNilBlock(t *testing.T, construct func()) {
	t.Helper()
	defer func() {
		if _, ok := recover().(runtime.Error); !ok {
			t.Error("nil block did not panic with a runtime error")
		}
	}()
	construct()
}

func TestGoLeanAESGCMForSSH(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_AES_GCM_SSH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var keys [][]byte
	if err := gob.NewDecoder(f).Decode(&keys); err != nil {
		t.Fatal(err)
	}
	if len(keys) != 51007 || len(keys[0]) != 0 {
		t.Fatalf("unexpected key fixture with %d rows", len(keys))
	}
	constructors := []struct {
		name       string
		construct  func(*aes.Block) (*GCMWithCounterNonce, error)
		startReady bool
	}{
		{"SSH", NewGCMForSSH, false},
		{"TLS 1.2", NewGCMForTLS12, true},
		{"counter nonce", NewGCMWithCounterNonce, false},
	}
	for _, cfg := range constructors {
		t.Run(cfg.name, func(t *testing.T) {
			checkNilBlock(t, func() { cfg.construct(nil) })
			for i, key := range keys[1:] {
				block, err := aes.New(key)
				if err != nil {
					t.Fatal(err)
				}
				before := *block
				got, err := cfg.construct(block)
				if err != nil || got == nil || *block != before {
					t.Fatalf("row %d: bad constructor result or source mutation, error %v", i+1, err)
				}
				*block = aes.Block{}
				if got.g.cipher != before || got.g.nonceSize != 12 || got.g.tagSize != 16 ||
					got.prefixReady || got.prefix != 0 || got.startReady != cfg.startReady ||
					got.start != 0 || got.next != 0 {
					t.Fatalf("row %d: wrong initial GCM state", i+1)
				}
			}
		})
	}
	xorConstructors := []struct {
		name      string
		construct func(*aes.Block) (*GCMWithXORCounterNonce, error)
	}{
		{"XOR counter nonce", NewGCMWithXORCounterNonce},
		{"TLS 1.3", NewGCMForTLS13},
		{"HPKE", NewGCMForHPKE},
	}
	for _, cfg := range xorConstructors {
		t.Run(cfg.name, func(t *testing.T) {
			checkNilBlock(t, func() { cfg.construct(nil) })
			for i, key := range keys[1:] {
				block, err := aes.New(key)
				if err != nil {
					t.Fatal(err)
				}
				before := *block
				got, err := cfg.construct(block)
				if err != nil || got == nil || *block != before {
					t.Fatalf("row %d: bad constructor result or source mutation, error %v", i+1, err)
				}
				*block = aes.Block{}
				if got.g.cipher != before || got.g.nonceSize != 12 || got.g.tagSize != 16 ||
					got.ready || got.prefix != 0 || got.mask != 0 || got.next != 0 {
					t.Fatalf("row %d: wrong initial XOR-counter GCM state", i+1)
				}
			}
		})
	}
}
