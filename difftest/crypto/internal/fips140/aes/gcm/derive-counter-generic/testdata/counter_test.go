package gcm

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanDeriveCounterGeneric(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_GCM_DERIVE_COUNTER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key    [16]byte
		Nonce  []byte
		Output [16]byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51033 {
		t.Fatalf("read %d cases, want 51033", len(rows))
	}
	for i, row := range rows {
		key := row.Key
		var counter [16]byte
		deriveCounterGeneric(&key, &counter, row.Nonce)
		if counter != row.Output || key != row.Key {
			t.Fatalf("row %d: got %x, want %x, or key changed", i, counter, row.Output)
		}
	}
}
