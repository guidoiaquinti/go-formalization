package aes

import (
	"bytes"
	"crypto/internal/fips140"
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanCBCEncGeneric(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_AES_CBC_ENC_GENERIC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key, Source, Output []byte
		IV, Next            [16]byte
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51015 {
		t.Fatalf("read %d cases, want 51015", len(rows))
	}
	type cbcEntry struct {
		name      string
		operation func(*Block, *[16]byte, []byte, []byte)
	}
	encryptions := []cbcEntry{{"cryptBlocksEncGeneric", cryptBlocksEncGeneric}}
	decryptions := []cbcEntry{{"cryptBlocksDecGeneric", cryptBlocksDecGeneric}}
	switch runtime.GOARCH {
	case "s390x", "ppc64", "ppc64le":
		t.Log("cbc_noasm.go wrapper comparison is unavailable on this build profile")
	default:
		encryptions = append(encryptions, cbcEntry{"cryptBlocksEnc", cryptBlocksEnc})
		decryptions = append(decryptions, cbcEntry{"cryptBlocksDec", cryptBlocksDec})
	}
	for i, row := range rows {
		block, err := New(row.Key)
		if err != nil {
			t.Fatal(err)
		}
		before := *block
		for _, entry := range encryptions {
			iv := row.IV
			src := bytes.Clone(row.Source)
			out := bytes.Repeat([]byte{0xa5}, len(src)+1)
			entry.operation(block, &iv, out, src)
			if !bytes.Equal(out[:len(src)], row.Output) || out[len(src)] != 0xa5 ||
				iv != row.Next || *block != before || !bytes.Equal(src, row.Source) {
				t.Fatalf("row %d, %s: wrong CBC output, IV, suffix or source state", i, entry.name)
			}
			iv = row.IV
			split := min(len(src), 16)
			entry.operation(block, &iv, src[:split], src[:split])
			entry.operation(block, &iv, src[split:], src[split:])
			if !bytes.Equal(src, row.Output) || iv != row.Next || *block != before {
				t.Fatalf("row %d, %s: split in-place CBC produced wrong output or state", i, entry.name)
			}
		}
		encrypter := NewCBCEncrypter(block, row.IV)
		source := bytes.Clone(row.Source)
		destination := bytes.Repeat([]byte{0xa5}, len(source)+1)
		fips140.ResetServiceIndicator()
		encrypter.CryptBlocks(destination, source)
		if !bytes.Equal(destination[:len(source)], row.Output) || destination[len(source)] != 0xa5 ||
			!bytes.Equal(source, row.Source) || encrypter.iv != row.Next ||
			encrypter.b != before || !fips140.ServiceIndicator() {
			t.Fatalf("row %d: CBCEncrypter.CryptBlocks output, state or indicator differs", i)
		}
		encrypter.SetIV(row.IV[:])
		fips140.RecordNonApproved()
		split := min(len(source), 16)
		encrypter.CryptBlocks(source[:split], source[:split])
		encrypter.CryptBlocks(source[split:], source[split:])
		if !bytes.Equal(source, row.Output) || encrypter.iv != row.Next ||
			encrypter.b != before || fips140.ServiceIndicator() {
			t.Fatalf("row %d: split in-place encrypter output, state or indicator differs", i)
		}
		decrypter := NewCBCDecrypter(block, row.IV)
		input := bytes.Clone(row.Output)
		destination = bytes.Repeat([]byte{0xa5}, len(input)+1)
		fips140.ResetServiceIndicator()
		decrypter.CryptBlocks(destination, input)
		if !bytes.Equal(destination[:len(input)], row.Source) || destination[len(input)] != 0xa5 ||
			!bytes.Equal(input, row.Output) || decrypter.iv != row.Next ||
			decrypter.b != before || !fips140.ServiceIndicator() {
			t.Fatalf("row %d: CBCDecrypter.CryptBlocks output, state or indicator differs", i)
		}
		decrypter.SetIV(row.IV[:])
		fips140.RecordNonApproved()
		split = min(len(input), 16)
		decrypter.CryptBlocks(input[:split], input[:split])
		decrypter.CryptBlocks(input[split:], input[split:])
		if !bytes.Equal(input, row.Source) || decrypter.iv != row.Next ||
			decrypter.b != before || fips140.ServiceIndicator() {
			t.Fatalf("row %d: split in-place decrypter output, state or indicator differs", i)
		}
		for _, entry := range decryptions {
			iv := row.IV
			ciphertext := bytes.Clone(row.Output)
			out := bytes.Repeat([]byte{0xa5}, len(ciphertext)+1)
			raised := invokeCBCDecrypt(entry.operation, block, &iv, out, ciphertext)
			if len(ciphertext) == 0 {
				if _, ok := raised.(runtime.Error); !ok || iv != row.IV || out[0] != 0xa5 || *block != before {
					t.Fatalf("row %d, %s: empty decryption changed state or did not panic: %v", i, entry.name, raised)
				}
				continue
			}
			if raised != nil || !bytes.Equal(out[:len(ciphertext)], row.Source) ||
				out[len(ciphertext)] != 0xa5 || iv != row.Next ||
				*block != before || !bytes.Equal(ciphertext, row.Output) {
				t.Fatalf("row %d, %s: wrong CBC plaintext, IV, suffix or source state, panic %v", i, entry.name, raised)
			}
			iv = row.IV
			entry.operation(block, &iv, ciphertext[:16], ciphertext[:16])
			if len(ciphertext) > 16 {
				entry.operation(block, &iv, ciphertext[16:], ciphertext[16:])
			}
			if !bytes.Equal(ciphertext, row.Source) || iv != row.Next || *block != before {
				t.Fatalf("row %d, %s: split in-place decryption produced wrong output or state", i, entry.name)
			}
		}
	}
	var enc *CBCEncrypter
	var dec *CBCDecrypter
	t.Run("encrypter validation", func(t *testing.T) { checkCBCValidation(t, enc.CryptBlocks) })
	t.Run("decrypter validation", func(t *testing.T) { checkCBCValidation(t, dec.CryptBlocks) })

}

func invokeCBCDecrypt(operation func(*Block, *[16]byte, []byte, []byte), block *Block, iv *[16]byte, dst, src []byte) (raised any) {
	defer func() { raised = recover() }()
	operation(block, iv, dst, src)
	return nil
}

func checkCBCValidation(t *testing.T, operation func(dst, src []byte)) {
	t.Helper()
	for _, profile := range []struct {
		src, dst int
		overlap  bool
		want     string
		approved bool
	}{
		{15, 0, false, "crypto/cipher: input not full blocks", false},
		{16, 15, true, "crypto/cipher: output smaller than input", false},
		{16, 16, true, "crypto/cipher: invalid buffer overlap", false},
		{0, 0, false, "", true},
		{16, 16, false, "nil", true},
	} {
		storage := bytes.Repeat([]byte{0xa5}, 33)
		offset := 17
		if profile.overlap {
			offset = 1
		}
		src, dst := storage[:profile.src], storage[offset:offset+profile.dst]
		fips140.ResetServiceIndicator()
		raised := invokeCBCMethod(operation, dst, src)
		want := any(profile.want)
		if profile.want == "" {
			want = nil
		}
		if profile.want == "nil" {
			if _, ok := raised.(runtime.Error); !ok {
				t.Fatalf("expected nil receiver panic, got %v", raised)
			}
		} else if raised != want {
			t.Fatalf("source %d destination %d: got panic %v, want %v", profile.src, profile.dst, raised, want)
		}
		if !bytes.Equal(storage, bytes.Repeat([]byte{0xa5}, 33)) || fips140.ServiceIndicator() != profile.approved {
			t.Fatalf("source %d destination %d: changed buffer or wrong indicator", profile.src, profile.dst)
		}
	}
}

func invokeCBCMethod(operation func(dst, src []byte), dst, src []byte) (raised any) {
	defer func() { raised = recover() }()
	operation(dst, src)
	return nil
}
