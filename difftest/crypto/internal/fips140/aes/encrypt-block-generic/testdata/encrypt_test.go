package aes

import (
	"bytes"
	"crypto/internal/impl"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanEncryptGeneric(t *testing.T) {
	impl.Select("aes", "")
	defer impl.Reset("aes")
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
		var block blockExpanded
		newBlockExpanded(&block, row.Key)
		before := block
		input := row.Input
		var output [17]byte
		output[16] = 0xa5
		encryptBlockGeneric(&block, output[:], input[:])
		if !bytes.Equal(output[:16], row.Output[:]) || output[16] != 0xa5 ||
			input != row.Input || block != before {
			t.Fatalf("row %d: encryption, destination suffix or input state differs", i)
		}
		encryptBlockGeneric(&block, input[:], input[:])
		if input != row.Output || block != before {
			t.Fatalf("row %d: in-place encryption differs", i)
		}
		ciphertext := row.Output
		output[16] = 0xa5
		decryptBlockGeneric(&block, output[:], ciphertext[:])
		if !bytes.Equal(output[:16], row.Input[:]) || output[16] != 0xa5 ||
			ciphertext != row.Output || block != before {
			t.Fatalf("row %d: decryption, destination suffix or input state differs", i)
		}
		decryptBlockGeneric(&block, ciphertext[:], ciphertext[:])
		if ciphertext != row.Input || block != before {
			t.Fatalf("row %d: in-place decryption differs", i)
		}
	}
}
