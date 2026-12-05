package cipher

import (
	"bytes"
	"crypto/internal/fips140"
	"encoding/gob"
	"os"
	"testing"
)

func invokeAuth(out []byte, key, mask *[16]byte, ciphertext, aad []byte) (raised any) {
	defer func() { raised = recover() }()
	gcmAuth(out, key, mask, ciphertext, aad)
	return nil
}

func TestGoLeanCipherGCMAuth(t *testing.T) {
	defer fips140.ResetServiceIndicator()
	f, err := os.Open(os.Getenv("GOLEAN_GCM_AUTH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key, Mask           [16]byte
		Cipher, AAD, Output []byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51064 {
		t.Fatalf("read %d cases, want 51064", len(rows))
	}
	for i, row := range rows {
		out := bytes.Repeat([]byte{0xa5}, len(row.Output))
		key, mask := row.Key, row.Mask
		ciphertext, aad := bytes.Clone(row.Cipher), bytes.Clone(row.AAD)
		fips140.ResetServiceIndicator()
		fips140.RecordApproved()
		raised := invokeAuth(out, &key, &mask, ciphertext, aad)
		fips140.RecordApproved()
		if fips140.ServiceIndicator() {
			t.Fatalf("row %d: GHASH did not leave the indicator non-approved", i)
		}
		if !bytes.Equal(ciphertext, row.Cipher) || !bytes.Equal(aad, row.AAD) {
			t.Fatalf("row %d: input changed", i)
		}
		var wantPanic any
		if len(out) < 16 {
			wantPanic = "subtle.XORBytes: dst too short"
		}
		if raised != wantPanic || !bytes.Equal(out, row.Output) || key != row.Key || mask != row.Mask {
			t.Fatalf("row %d: got %x and panic %v, want %x and %v", i, out, raised, row.Output, wantPanic)
		}
	}
}
