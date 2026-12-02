package aes

import (
	"bytes"
	"crypto/internal/impl"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanEncryptAsm(t *testing.T) {
	defer impl.Reset("aes")
	active := false
	for _, name := range impl.List("aes") {
		if impl.Select("aes", name) {
			active = true
			t.Logf("direct encryptBlockAsm with %s", name)
			break
		}
	}
	if !active {
		t.Log("hardware AES unavailable")
		return
	}
	f, err := os.Open(os.Getenv("GOLEAN_AES_ENCRYPT_GENERIC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key           []byte
		Input, Output [16]byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51003 {
		t.Fatalf("read %d cases, want 51003", len(rows))
	}
	for i, row := range rows {
		rounds := len(row.Key)/4 + 6
		var enc, dec [60]uint32
		expandKeyAsm(rounds, &row.Key[0], &enc[0], &dec[0])
		original := enc
		src := row.Input
		var out [17]byte
		out[16] = 0xa5
		encryptBlockAsm(rounds, &enc[0], &out[0], &src[0])
		if !bytes.Equal(out[:16], row.Output[:]) || out[16] != 0xa5 ||
			src != row.Input || enc != original {
			t.Fatalf("row %d: assembly ciphertext, suffix or source state differs", i)
		}
		encryptBlockAsm(rounds, &enc[0], &src[0], &src[0])
		if src != row.Output || enc != original {
			t.Fatalf("row %d: in-place assembly encryption differs", i)
		}
		original = dec
		src = row.Output
		decryptBlockAsm(rounds, &dec[0], &out[0], &src[0])
		if !bytes.Equal(out[:16], row.Input[:]) || out[16] != 0xa5 ||
			src != row.Output || dec != original {
			t.Fatalf("row %d: assembly plaintext, suffix or source state differs", i)
		}
		decryptBlockAsm(rounds, &dec[0], &src[0], &src[0])
		if src != row.Input || dec != original {
			t.Fatalf("row %d: in-place assembly decryption differs", i)
		}
	}
}
