package aes

import (
	"bytes"
	"crypto/internal/impl"
	"encoding/gob"
	"math/bits"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanExpandKeyAsm(t *testing.T) {
	defer impl.Reset("aes")
	active := false
	for _, name := range impl.List("aes") {
		if impl.Select("aes", name) {
			active = true
			t.Logf("direct expandKeyAsm with %s", name)
			break
		}
	}
	if !active {
		t.Log("hardware AES unavailable")
		return
	}
	f, err := os.Open(os.Getenv("GOLEAN_AES_EXPAND_KEY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Key      []byte
		Enc, Dec []uint32
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51009 {
		t.Fatalf("read %d cases, want 51009", len(rows))
	}
	const unused = 0xdecafbad
	for i, row := range rows {
		rounds := len(row.Key)/4 + 6
		key := bytes.Clone(row.Key)
		var enc, dec [64]uint32
		for j := range enc {
			enc[j], dec[j] = unused, unused
		}
		expandKeyAsm(rounds, &key[0], &enc[0], &dec[0])
		checkExpandedWords(t, i, "encryption", enc, row.Enc, unused)
		checkExpandedWords(t, i, "decryption", dec, row.Dec, unused)
		if runtime.GOARCH == "arm64" {
			for j := range enc {
				enc[j] = unused
			}
			expandKeyAsm(rounds, &key[0], &enc[0], nil)
			checkExpandedWords(t, i, "encryption with nil decryption output", enc, row.Enc, unused)
		}
		if !bytes.Equal(key, row.Key) {
			t.Fatalf("row %d: changed the input key", i)
		}
	}
}

func checkExpandedWords(t *testing.T, row int, name string, words [64]uint32, expected []uint32, unused uint32) {
	t.Helper()
	for j, want := range expected {
		if got := bits.ReverseBytes32(words[j]); got != want {
			t.Fatalf("row %d: %s word %d = %08x, want %08x", row, name, j, got, want)
		}
	}
	for j, got := range words[len(expected):] {
		if got != unused {
			t.Fatalf("row %d: %s changed inactive word %d", row, name, len(expected)+j)
		}
	}
}
