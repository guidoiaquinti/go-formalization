package cipher

import (
	"bytes"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanDeriveCounter(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_GCM_DERIVE_COUNTER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key, Initial, Cipher [16]byte
		Nonce                []byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51033 {
		t.Fatalf("read %d cases, want 51033", len(rows))
	}
	for i, row := range rows {
		key, counter := row.Key, row.Initial
		nonce := bytes.Clone(row.Nonce)
		deriveCounter(&key, &counter, nonce)
		if counter != row.Cipher || key != row.Key || !bytes.Equal(nonce, row.Nonce) {
			t.Fatalf("row %d: got %x, want %x, or input changed", i, counter, row.Cipher)
		}
	}
}
