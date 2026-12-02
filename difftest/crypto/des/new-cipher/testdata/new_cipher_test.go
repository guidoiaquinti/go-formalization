package des

import (
	"crypto/fips140"
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanDESNewCipher(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DES_CIPHER_KEYS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var keys [][]byte
	if err := gob.NewDecoder(f).Decode(&keys); err != nil {
		t.Fatal(err)
	}
	if len(keys) != 25509 {
		t.Fatalf("got %d profiles, want 25509", len(keys))
	}
	enforced := os.Getenv("GODEBUG") == "fips140=only"
	if fips140.Enforced() != enforced {
		t.Fatal("unexpected startup enforcement mode")
	}
	for i, key := range keys {
		block, err := NewCipher(key)
		switch {
		case enforced:
			if block != nil || err == nil || err.Error() != "crypto/des: use of DES is not allowed in FIPS 140-only mode" {
				t.Fatalf("row %d: unexpected FIPS result %T, %v", i, block, err)
			}
		case len(key) != 8:
			if block != nil || err != KeySizeError(len(key)) {
				t.Fatalf("row %d: unexpected key-size result %T, %v", i, block, err)
			}
		default:
			actual, ok := block.(*desCipher)
			if err != nil || !ok || actual == nil {
				t.Fatalf("row %d: unexpected constructor result %T, %v", i, block, err)
			}
			var want desCipher
			want.generateSubkeys(key)
			if *actual != want || actual.BlockSize() != 8 {
				t.Fatalf("row %d: incorrect subkeys or block size", i)
			}
		}
		triple, err := NewTripleDESCipher(key)
		switch {
		case enforced:
			if triple != nil || err == nil || err.Error() != "crypto/des: use of TripleDES is not allowed in FIPS 140-only mode" {
				t.Fatalf("row %d: unexpected Triple DES FIPS result %T, %v", i, triple, err)
			}
		case len(key) != 24:
			if triple != nil || err != KeySizeError(len(key)) {
				t.Fatalf("row %d: unexpected Triple DES key-size result %T, %v", i, triple, err)
			}
		default:
			actual, ok := triple.(*tripleDESCipher)
			if err != nil || !ok || actual == nil {
				t.Fatalf("row %d: unexpected Triple DES constructor result %T, %v", i, triple, err)
			}
			var want tripleDESCipher
			want.cipher1.generateSubkeys(key[:8])
			want.cipher2.generateSubkeys(key[8:16])
			want.cipher3.generateSubkeys(key[16:])
			if *actual != want || actual.BlockSize() != 8 {
				t.Fatalf("row %d: incorrect Triple DES subkey order or block size", i)
			}
		}
	}
}
