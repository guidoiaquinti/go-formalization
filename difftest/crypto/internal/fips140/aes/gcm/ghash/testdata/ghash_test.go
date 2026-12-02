package gcm

import (
	"bytes"
	"crypto/internal/fips140"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanGhash(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_GHASH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key             [16]byte
		Inputs          [][]byte
		Alias           bool
		Output, Wrapped [16]byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51004 {
		t.Fatalf("read %d cases, want 51004", len(rows))
	}
	for i, row := range rows {
		wrappedKey := row.Key
		fips140.ResetServiceIndicator()
		fips140.RecordApproved()
		if !fips140.ServiceIndicator() {
			t.Fatal("expected approved indicator before GHASH")
		}
		wrapped := GHASH(&wrappedKey, row.Inputs...)
		fips140.RecordApproved()
		if fips140.ServiceIndicator() || wrappedKey != row.Key ||
			len(wrapped) != 16 || cap(wrapped) != 16 || !bytes.Equal(wrapped, row.Wrapped[:]) {
			t.Fatalf("row %d: wrong exported hash, key, slice shape or service indicator", i)
		}
		wrapped[0] ^= 0xff
		if again := GHASH(&wrappedKey, row.Inputs...); !bytes.Equal(again, row.Wrapped[:]) ||
			wrapped[0] != row.Wrapped[0]^0xff {
			t.Fatalf("row %d: GHASH calls share result storage", i)
		}

		key := row.Key
		output := [16]byte{0xa5, 0xff}
		out := &output
		if row.Alias {
			out = &key
		}
		ghash(out, &key, row.Inputs...)
		if *out != row.Output || (!row.Alias && key != row.Key) {
			t.Fatalf("row %d: got %x, want %x, or key changed", i, *out, row.Output)
		}
	}
}
