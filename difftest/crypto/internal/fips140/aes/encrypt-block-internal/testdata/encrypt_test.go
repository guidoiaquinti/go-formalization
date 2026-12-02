package aes

import (
	"bytes"
	"crypto/internal/fips140"
	"crypto/internal/impl"
	"encoding/gob"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanEncryptInternal(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_AES_ENCRYPT_INTERNAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key           []byte
		Input, Output [16]byte
		Suffix        int
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51003 {
		t.Fatalf("read %d cases, want 51003", len(rows))
	}
	defer impl.Reset("aes")
	for _, name := range append([]string{""}, impl.List("aes")...) {
		if !impl.Select("aes", name) {
			continue
		}
		t.Logf("tested implementation %q", name)
		for i, row := range rows {
			block, err := New(row.Key)
			if err != nil {
				t.Fatal(err)
			}
			before := *block
			input := row.Input
			want := append(row.Output[:], bytes.Repeat([]byte{0xa5}, row.Suffix)...)
			out := bytes.Repeat([]byte{0xa5}, len(want))
			fips140.ResetServiceIndicator()
			fips140.RecordApproved()
			EncryptBlockInternal(block, out, input[:])
			if !bytes.Equal(out, want) || input != row.Input || *block != before || !fips140.ServiceIndicator() {
				t.Fatalf("row %d: wrong disjoint output, input state or indicator with %q", i, name)
			}
			out = append(input[:], bytes.Repeat([]byte{0xa5}, row.Suffix)...)
			EncryptBlockInternal(block, out, out)
			if !bytes.Equal(out, want) || *block != before || !fips140.ServiceIndicator() {
				t.Fatalf("row %d: wrong exact-overlap output, key or indicator with %q", i, name)
			}
			input = row.Input
			out = bytes.Repeat([]byte{0xa5}, len(want))
			encryptBlock(block, out, input[:])
			if !bytes.Equal(out, want) || input != row.Input || *block != before {
				t.Fatalf("row %d: wrong direct encryptBlock output or state with %q", i, name)
			}
			input = row.Input
			fips140.ResetServiceIndicator()
			fips140.RecordApproved()
			out = bytes.Repeat([]byte{0xa5}, len(want))
			block.Encrypt(out, input[:])
			if !bytes.Equal(out, want) || input != row.Input || *block != before || fips140.ServiceIndicator() {
				t.Fatalf("row %d: wrong Block.Encrypt output, state or indicator with %q", i, name)
			}
			out = append(input[:], bytes.Repeat([]byte{0xa5}, row.Suffix)...)
			block.Encrypt(out, out)
			if !bytes.Equal(out, want) || *block != before || fips140.ServiceIndicator() {
				t.Fatalf("row %d: wrong Block.Encrypt exact-overlap output, key or indicator with %q", i, name)
			}
			fips140.ResetServiceIndicator()
			fips140.RecordApproved()
			wantPlain := append(row.Input[:], bytes.Repeat([]byte{0xa5}, row.Suffix)...)
			ciphertext := row.Output
			out = bytes.Repeat([]byte{0xa5}, len(wantPlain))
			block.Decrypt(out, ciphertext[:])
			if !bytes.Equal(out, wantPlain) || ciphertext != row.Output || *block != before || fips140.ServiceIndicator() {
				t.Fatalf("row %d: wrong Block.Decrypt output, state or indicator with %q", i, name)
			}
			out = append(ciphertext[:], bytes.Repeat([]byte{0xa5}, row.Suffix)...)
			block.Decrypt(out, out)
			if !bytes.Equal(out, wantPlain) || *block != before || fips140.ServiceIndicator() {
				t.Fatalf("row %d: wrong Block.Decrypt exact-overlap output, key or indicator with %q", i, name)
			}
			ciphertext = row.Output
			out = bytes.Repeat([]byte{0xa5}, len(wantPlain))
			decryptBlock(block, out, ciphertext[:])
			if !bytes.Equal(out, wantPlain) || ciphertext != row.Output || *block != before {
				t.Fatalf("row %d: wrong direct decryptBlock output or state with %q", i, name)
			}
		}
		checkBlockDispatch(t, name, "encryptBlock", encryptBlock)
		checkBlockDispatch(t, name, "decryptBlock", decryptBlock)
		checkBlockValidation(t, "Encrypt", (*Block).Encrypt)
		checkBlockValidation(t, "Decrypt", (*Block).Decrypt)
	}
}

func checkBlockValidation(t *testing.T, name string, operation func(*Block, []byte, []byte)) {
	t.Helper()
	for _, profile := range []struct {
		src, dst int
		message  string
	}{
		{15, 15, "crypto/aes: input not full block"},
		{15, 16, "crypto/aes: input not full block"},
		{16, 15, "crypto/aes: output not full block"},
		{16, 16, "crypto/aes: invalid buffer overlap"},
	} {
		backing := bytes.Repeat([]byte{0xa5}, 17)
		before := bytes.Clone(backing)
		fips140.ResetServiceIndicator()
		fips140.RecordApproved()
		var block *Block
		raised := invokeBlockOperation(operation, block, backing[1:1+profile.dst], backing[:profile.src])
		if raised != profile.message || !bytes.Equal(backing, before) || fips140.ServiceIndicator() {
			t.Fatalf("%s source %d destination %d: got panic %v, mutation or approved indicator",
				name, profile.src, profile.dst, raised)
		}
	}
}

func invokeBlockOperation(operation func(*Block, []byte, []byte), block *Block, dst, src []byte) (raised any) {
	defer func() { raised = recover() }()
	operation(block, dst, src)
	return nil
}

func checkBlockDispatch(t *testing.T, name, symbol string, operation func(*Block, []byte, []byte)) {
	t.Helper()
	switch runtime.GOARCH {
	case "amd64", "arm64", "ppc64", "ppc64le":
	default:
		return
	}
	block, err := New(make([]byte, 16))
	if err != nil {
		t.Fatal(err)
	}
	out := [16]byte{0xa5}
	before := out
	// An empty source traps before either backend writes, but the assembly
	// wrapper indexes byte zero while the generic backend checks byte fifteen.
	raised := invokeBlockOperation(operation, block, out[:], nil)
	bounds, ok := raised.(runtime.Error)
	want := "index out of range [15] with length 0"
	if name != "" {
		want = "index out of range [0] with length 0"
	}
	if !ok || !strings.Contains(bounds.Error(), want) || out != before {
		t.Fatalf("%s implementation %q: got %v or destination mutation, want %q", symbol, name, raised, want)
	}
	t.Logf("%s implementation %q bounds check: %s", symbol, name, want)
}
