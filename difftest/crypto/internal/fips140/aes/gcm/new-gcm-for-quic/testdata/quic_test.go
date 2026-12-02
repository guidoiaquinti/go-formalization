package gcm

import (
	"crypto/internal/fips140/aes"
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func invokeQUIC(block *aes.Block, iv []byte) (out *GCMWithXORCounterNonce, err error, raised any) {
	defer func() { raised = recover() }()
	out, err = NewGCMForQUIC(block, iv)
	return out, err, nil
}

func TestGoLeanGCMForQUIC(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_GCM_FOR_QUIC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key, IV []byte
		Prefix  uint32
		Mask    uint64
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51100 {
		t.Fatalf("read %d cases, want 51100", len(rows))
	}
	const badLength = "crypto/cipher: incorrect nonce length given to SetNoncePrefixAndMask"
	for i, row := range rows {
		var block *aes.Block
		var before aes.Block
		if len(row.Key) != 0 {
			block, err = aes.New(row.Key)
			if err != nil {
				t.Fatal(err)
			}
			before = *block
		}
		out, gotErr, raised := invokeQUIC(block, row.IV)
		if block != nil && *block != before {
			t.Fatalf("row %d: source block modified", i)
		}
		switch {
		case block == nil:
			if _, ok := raised.(runtime.Error); !ok {
				t.Fatalf("row %d: expected nil block panic, got %v", i, raised)
			}
		case len(row.IV) != 12:
			if raised != nil || out != nil || gotErr == nil || gotErr.Error() != badLength {
				t.Fatalf("row %d: wrong length rejection, error %v and panic %v", i, gotErr, raised)
			}
		default:
			if raised != nil || gotErr != nil || out == nil {
				t.Fatalf("row %d: unexpected error %v or panic %v", i, gotErr, raised)
			}
			*block = aes.Block{}
			row.IV[0] ^= 0xff
			if out.g.cipher != before || out.g.nonceSize != 12 || out.g.tagSize != 16 ||
				!out.ready || out.prefix != row.Prefix || out.mask != row.Mask || out.next != 0 {
				t.Fatalf("row %d: wrong QUIC GCM state", i)
			}
		}
	}
}
