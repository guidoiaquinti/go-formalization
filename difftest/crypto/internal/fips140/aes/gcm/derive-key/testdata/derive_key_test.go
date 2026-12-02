package gcm

import (
	"crypto/internal/fips140/aes"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanCounterKDFDeriveKey(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COUNTER_KDF_DERIVE_KEY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key     []byte
		Label   byte
		Context [12]byte
		Output  [32]byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51768 {
		t.Fatalf("read %d cases, want 51768", len(rows))
	}
	for i, row := range rows {
		block, err := aes.New(row.Key)
		if err != nil {
			t.Fatal(err)
		}
		kdf := NewCounterKDF(block)
		before := *kdf
		got := kdf.DeriveKey(row.Label, row.Context)
		if got != row.Output || *kdf != before {
			t.Fatalf("row %d: got %x, want %x, or unexpected mutation", i, got, row.Output)
		}
	}
}
