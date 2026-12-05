package ecdsa

import (
	"bufio"
	"crypto/elliptic"
	fips "crypto/internal/fips140/ecdsa"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanParseUncompressedPublicKeyHelper(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ECDSA_PARSE_PUBLIC_HELPER"))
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
		var key *PublicKey
		switch bits {
		case 224:
			key, err = parseUncompressedPublicKey(fips.P224(), curve, raw)
		case 256:
			key, err = parseUncompressedPublicKey(fips.P256(), curve, raw)
		case 384:
			key, err = parseUncompressedPublicKey(fips.P384(), curve, raw)
		case 521:
			key, err = parseUncompressedPublicKey(fips.P521(), curve, raw)
		default:
			t.Fatalf("unexpected curve width %d", bits)
		}
		if want, failure := strings.CutPrefix(expected, "error "); failure {
			if key != nil || err == nil || err.Error() != want {
				t.Fatalf("curve=%s input=%x: helper=(%v, %v), want nil and %q", tag, raw, key, err, want)
			}
		} else if err != nil || key == nil || key.Curve != curve || key.X.String()+" "+key.Y.String() != expected {
			t.Fatalf("curve=%s input=%x: helper=(%v, %v), want %q", tag, raw, key, err, expected)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 50440 {
		t.Fatalf("read %d helper inputs, want 50440", count)
	}
}
