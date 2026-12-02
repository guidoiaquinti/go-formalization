package aes

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanAESNew(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_AES_NEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	sentinel, err := New(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	rows := 0
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 || fields[0] != strconv.Itoa(strconv.IntSize) ||
			fields[1] != strconv.Itoa(len(fields)-2) {
			t.Fatalf("row %d: unexpected key fixture", rows)
		}
		var key []byte
		if rows != 0 {
			key = make([]byte, len(fields)-2)
		}
		for i, field := range fields[2:] {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			key[i] = byte(b)
		}
		block, err := New(key)
		storage := *sentinel
		outlined, outlinedErr := newOutlined(&storage, key)
		size := len(key)
		switch size {
		case 16, 24, 32:
			if err != nil || block == nil || block.BlockSize() != 16 {
				t.Fatalf("row %d: block %v, error %v", rows, block, err)
			}
			if outlinedErr != nil || outlined != &storage {
				t.Fatalf("row %d: outlined constructor did not reuse storage: %p / %v", rows, outlined, outlinedErr)
			}
			var input, prior, after, decrypted, outlinedOutput [16]byte
			block.Encrypt(prior[:], input[:])
			for i := range key {
				key[i] ^= 0xff
			}
			block.Encrypt(after[:], input[:])
			block.Decrypt(decrypted[:], after[:])
			outlined.Encrypt(outlinedOutput[:], input[:])
			if after != prior || decrypted != input || outlinedOutput != prior {
				t.Fatalf("row %d: key mutation or round trip changed result", rows)
			}
		default:
			want := fmt.Sprintf("crypto/aes: invalid key size %d", size)
			if actual, ok := outlinedErr.(KeySizeError); outlined != nil || !ok ||
				int(actual) != size || actual.Error() != want || storage != *sentinel {
				t.Fatalf("row %d: outlined constructor returned %v / %v or mutated rejected storage", rows, outlined, outlinedErr)
			}
			if actual, ok := err.(KeySizeError); block != nil || !ok || int(actual) != size || actual.Error() != want {
				t.Fatalf("row %d: block %v, error %T %v", rows, block, err, err)
			}
		}
		rows++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if rows != 51001 {
		t.Fatalf("got %d rows, want 51001", rows)
	}
}
