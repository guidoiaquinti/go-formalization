package ecdsa

import (
	"bufio"
	"crypto/elliptic"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"
)

func TestGoLeanPointFromAffine(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ECDSA_FROM_AFFINE_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scan := bufio.NewScanner(file)
	curves := map[int]elliptic.Curve{224: elliptic.P224(), 256: elliptic.P256(), 384: elliptic.P384(), 521: elliptic.P521()}
	count := 0
	for scan.Scan() {
		count++
		profile, expected, ok := strings.Cut(scan.Text(), "\t")
		if !ok {
			t.Fatalf("malformed fixture row %q", scan.Text())
		}
		var bits int
		var x, y big.Int
		if _, err := fmt.Sscan(profile, &bits, &x, &y); err != nil || curves[bits] == nil {
			t.Fatalf("bad profile %q: %v", profile, err)
		}
		got, err := pointFromAffine(curves[bits], &x, &y)
		if expected == "negative coordinate" || expected == "overflowing coordinate" {
			if got != nil || err == nil || err.Error() != expected {
				t.Fatalf("%s: Go=(%x, %v), want nil and %q", profile, got, err, expected)
			}
		} else if err != nil || fmt.Sprintf("%x", got) != expected {
			t.Fatalf("%s: Go=(%x, %v), want %s", profile, got, err, expected)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 50432 {
		t.Fatalf("read %d inputs, want 50432", count)
	}
}
