package ecdsa

import (
	"bufio"
	"crypto/elliptic"
	fips "crypto/internal/fips140/ecdsa"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"
)

func TestGoLeanPrivateKeyBytesHelper(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ECDSA_PRIVATE_KEY_BYTES_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewScanner(file)
	rows := 0
	for input.Scan() {
		rows++
		profile, expected, ok := strings.Cut(input.Text(), "\t")
		if !ok {
			t.Fatalf("malformed fixture row %q", input.Text())
		}
		var tag, point int
		var d big.Int
		if _, err := fmt.Sscan(profile, &tag, &point, &d); err != nil {
			t.Fatal(err)
		}
		curve := map[int]elliptic.Curve{224: elliptic.P224(), 256: elliptic.P256(), 384: elliptic.P384(), 521: elliptic.P521()}[tag]
		if curve == nil {
			t.Fatalf("unexpected curve width %d", tag)
		}
		params := curve.Params()
		key := &PrivateKey{PublicKey: PublicKey{Curve: curve, X: params.Gx, Y: params.Gy}, D: &d}
		switch point {
		case 1:
			key.X = big.NewInt(-1)
		case 2:
			key.Y = new(big.Int).Lsh(big.NewInt(1), uint(tag))
		case 3:
			key.X, key.Y = new(big.Int), new(big.Int)
		}
		var got []byte
		switch tag {
		case 224:
			got, err = privateKeyBytes(fips.P224(), key)
		case 256:
			got, err = privateKeyBytes(fips.P256(), key)
		case 384:
			got, err = privateKeyBytes(fips.P384(), key)
		case 521:
			got, err = privateKeyBytes(fips.P521(), key)
		}
		if wantError, isError := strings.CutPrefix(expected, "error "); isError {
			if got != nil || err == nil || err.Error() != wantError {
				t.Fatalf("%s: helper=(%x, %v), want nil and %q", profile, got, err, wantError)
			}
		} else if err != nil || fmt.Sprintf("%x", got) != expected {
			t.Fatalf("%s: helper=(%x, %v), want %s", profile, got, err, expected)
		}
	}
	if err := input.Err(); err != nil {
		t.Fatal(err)
	}
	if rows != 50448 {
		t.Fatalf("read %d helper inputs, want 50448", rows)
	}
}
