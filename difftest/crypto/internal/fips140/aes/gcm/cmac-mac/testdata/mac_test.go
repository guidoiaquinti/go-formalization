package gcm

import (
	"bytes"
	"crypto/internal/fips140/aes"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanCMACMAC(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CMAC_MAC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key, Message []byte
		Tag          [16]byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51195 {
		t.Fatalf("read %d cases, want 51195", len(rows))
	}
	for i, row := range rows {
		block, err := aes.New(row.Key)
		if err != nil {
			t.Fatal(err)
		}
		mac := NewCMAC(block)
		before := *mac
		message := bytes.Clone(row.Message)
		tag := mac.MAC(row.Message)
		if tag != row.Tag || *mac != before || !bytes.Equal(row.Message, message) {
			t.Fatalf("row %d: got tag %x, want %x, or unexpected mutation", i, tag, row.Tag)
		}
	}
}
