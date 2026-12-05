package ecdsa

import (
	"bufio"
	"bytes"
	"crypto/elliptic"
	fips "crypto/internal/fips140/ecdsa"
	"crypto/internal/fips140/nistec"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanParseRawPrivateKeyHelper(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ECDSA_PARSE_RAW_HELPER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scan := bufio.NewScanner(file)
	curves := map[int]elliptic.Curve{224: elliptic.P224(), 256: elliptic.P256(), 384: elliptic.P384(), 521: elliptic.P521()}
	count := 0
	for scan.Scan() {
		count++
		tag, rest, ok := strings.Cut(scan.Text(), "\t")
		encoded, expected, hasExpected := strings.Cut(rest, "\t")
		if !ok || !hasExpected {
			t.Fatalf("malformed fixture row %q", scan.Text())
		}
		raw, err := hex.DecodeString(encoded)
		if err != nil {
			t.Fatal(err)
		}
		var bits int
		if _, err := fmt.Sscan(tag, &bits); err != nil {
			t.Fatal(err)
		}
		curve := curves[bits]
		original := bytes.Clone(raw)
		var key *PrivateKey
		switch bits {
		case 224:
			key, err = parseRawPrivateKey(fips.P224(), nistec.NewP224Point, curve, raw)
		case 256:
			key, err = parseRawPrivateKey(fips.P256(), nistec.NewP256Point, curve, raw)
		case 384:
			key, err = parseRawPrivateKey(fips.P384(), nistec.NewP384Point, curve, raw)
		case 521:
			key, err = parseRawPrivateKey(fips.P521(), nistec.NewP521Point, curve, raw)
		default:
			t.Fatalf("unexpected curve width %d", bits)
		}
		if !bytes.Equal(raw, original) {
			t.Fatalf("curve=%s helper changed input %x to %x", tag, original, raw)
		}
		if expected == "rejected" {
			if key != nil || err == nil {
				t.Fatalf("curve=%s input=%x: helper=(%v, %v), want nil and error", tag, raw, key, err)
			}
		} else if err != nil || key == nil || key.Curve != curve ||
			fmt.Sprintf("%s %s %s", key.D, key.X, key.Y) != expected {
			t.Fatalf("curve=%s input=%x: helper=(%v, %v), want D X Y = %q", tag, raw, key, err, expected)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 50436 {
		t.Fatalf("read %d helper inputs, want 50436", count)
	}
}
