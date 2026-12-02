package aes

import "testing"

func TestGoLeanAESBlockSize(t *testing.T) {
	var nilMode *CBCEncrypter
	if got := nilMode.BlockSize(); got != 16 {
		t.Fatalf("nil encrypter block size %d, want 16", got)
	}
	if got := new(CBCEncrypter).BlockSize(); got != 16 {
		t.Fatalf("zero encrypter block size %d, want 16", got)
	}
	var nilDecrypter *CBCDecrypter
	if got := nilDecrypter.BlockSize(); got != 16 {
		t.Fatalf("nil decrypter block size %d, want 16", got)
	}
	if got := new(CBCDecrypter).BlockSize(); got != 16 {
		t.Fatalf("zero decrypter block size %d, want 16", got)
	}
	var nilBlock *Block
	if got := nilBlock.BlockSize(); got != 16 {
		t.Fatalf("nil block size %d, want 16", got)
	}
	if got := new(Block).BlockSize(); got != 16 {
		t.Fatalf("zero block size %d, want 16", got)
	}
	for _, size := range []int{16, 24, 32} {
		block, err := New(make([]byte, size))
		if err != nil {
			t.Fatal(err)
		}
		if got := NewCBCEncrypter(block, [16]byte{}).BlockSize(); got != 16 {
			t.Fatalf("key size %d: encrypter block size %d, want 16", size, got)
		}
		if got := NewCBCDecrypter(block, [16]byte{}).BlockSize(); got != 16 {
			t.Fatalf("key size %d: decrypter block size %d, want 16", size, got)
		}
		if got := block.BlockSize(); got != 16 {
			t.Fatalf("key size %d: block size %d, want 16", size, got)
		}
	}
}
