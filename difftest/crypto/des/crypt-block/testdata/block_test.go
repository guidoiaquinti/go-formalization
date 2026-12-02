package des

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"os"
	"slices"
	"strconv"
	"testing"
)

func blockPanic(operation func([]byte, []byte), dst, src []byte) (raised any) {
	defer func() { raised = recover() }()
	operation(dst, src)
	return nil
}

func checkBlockValidation(t *testing.T, name string, operation func([]byte, []byte)) {
	storage := bytes.Repeat([]byte{0xa5}, 9)
	for _, profile := range []struct {
		dst, src []byte
		want     string
	}{
		{storage[1:1], storage[:7], "crypto/des: input not full block"},
		{storage[1:8], storage[:8], "crypto/des: output not full block"},
		{storage[1:9], storage[:8], "crypto/des: invalid buffer overlap"},
	} {
		before := bytes.Clone(storage)
		if got := blockPanic(operation, profile.dst, profile.src); got != profile.want || !bytes.Equal(storage, before) {
			t.Fatalf("%s validation: got %v, want %q without mutation", name, got, profile.want)
		}
	}
}

func checkBlockMethod(t *testing.T, row int, name string, operation func([]byte, []byte), src, want []byte) {
	t.Helper()
	source := bytes.Clone(src)
	dst := bytes.Repeat([]byte{0xa5}, 9)
	operation(dst, src)
	if !bytes.Equal(dst, want) || !bytes.Equal(src, source) {
		t.Fatalf("row %d: %s result or buffer preservation differs", row, name)
	}
	copy(dst, src)
	operation(dst, dst)
	if !bytes.Equal(dst, want) {
		t.Fatalf("row %d: in-place %s result differs", row, name)
	}
}

func TestGoLeanDESCryptBlock(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DES_CRYPT_BLOCK"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Word    uint64
		Keys    [16]uint64
		Decrypt bool
		Model   string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51128 {
		t.Fatalf("got %d profiles, want 51128", len(rows))
	}
	feistelBoxOnce.Do(initFeistelBox)
	block := new(desCipher)
	checkBlockValidation(t, "Encrypt", block.Encrypt)
	checkBlockValidation(t, "Decrypt", block.Decrypt)
	for i, row := range rows {
		src := binary.BigEndian.AppendUint64(nil, row.Word)
		dst := make([]byte, 9)
		dst[8] = 0xa5
		keys := row.Keys
		cryptBlock(keys[:], dst, src, row.Decrypt)
		got := binary.BigEndian.Uint64(dst)
		if strconv.FormatUint(got, 10) != row.Model || dst[8] != 0xa5 ||
			binary.BigEndian.Uint64(src) != row.Word || keys != row.Keys {
			t.Fatalf("row %d: Go %#x, Lean %s, or unexpected buffer/key mutation", i, got, row.Model)
		}
		inPlace := bytes.Clone(src)
		cryptBlock(keys[:], inPlace, inPlace, row.Decrypt)
		if !bytes.Equal(inPlace, dst[:8]) {
			t.Fatalf("row %d: in-place result differs", i)
		}
		enc := desCipher{subkeys: keys}
		if row.Decrypt {
			slices.Reverse(enc.subkeys[:])
		}
		dec := desCipher{subkeys: keys}
		if !row.Decrypt {
			slices.Reverse(dec.subkeys[:])
		}
		checkBlockMethod(t, i, "Encrypt", enc.Encrypt, src, dst)
		checkBlockMethod(t, i, "Decrypt", dec.Decrypt, src, dst)
		cryptBlock(keys[:], dst, dst, !row.Decrypt)
		if binary.BigEndian.Uint64(dst) != row.Word {
			t.Fatalf("row %d: opposite direction did not restore source", i)
		}
	}
}
