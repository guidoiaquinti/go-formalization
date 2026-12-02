package gcm

import (
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func invokeSetNonce(receiver *GCMWithXORCounterNonce, nonce []byte) (err error, panicValue any) {
	defer func() { panicValue = recover() }()
	return receiver.SetNoncePrefixAndMask(nonce), nil
}

func TestGoLeanSetNoncePrefixAndMask(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_GCM_SET_NONCE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Profile int
		Nonce   []byte
		Prefix  uint32
		Mask    uint64
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51075 {
		t.Fatalf("read %d cases, want 51075", len(rows))
	}
	const badLength = "crypto/cipher: incorrect nonce length given to SetNoncePrefixAndMask"
	const alreadyReady = "crypto/cipher: SetNoncePrefixAndMask called twice or after first Seal"
	for i, row := range rows {
		initial := GCMWithXORCounterNonce{g: GCM{nonceSize: 24}, ready: row.Profile == 2, prefix: 7, mask: 11, next: 19}
		state := initial
		receiver := &state
		if row.Profile == 0 {
			receiver = nil
		}
		err, panicValue := invokeSetNonce(receiver, row.Nonce)
		want := initial
		switch {
		case len(row.Nonce) != 12:
			if panicValue != nil || err == nil || err.Error() != badLength {
				t.Fatalf("row %d: got error %v and panic %v, want length error", i, err, panicValue)
			}
		case receiver == nil:
			if _, ok := panicValue.(runtime.Error); !ok {
				t.Fatalf("row %d: expected nil dereference, got %v", i, panicValue)
			}
		case initial.ready:
			if panicValue != nil || err == nil || err.Error() != alreadyReady {
				t.Fatalf("row %d: got error %v and panic %v, want ready error", i, err, panicValue)
			}
		default:
			if err != nil || panicValue != nil {
				t.Fatalf("row %d: unexpected error %v or panic %v", i, err, panicValue)
			}
			want.ready, want.prefix, want.mask = true, row.Prefix, row.Mask
		}
		if state != want {
			t.Fatalf("row %d: got state %+v, want %+v", i, state, want)
		}
	}
}
