package ecdsa

import (
	"bufio"
	"crypto/elliptic"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

func callPointToAffine(curve elliptic.Curve, raw []byte) (result string) {
	defer func() {
		if raised := recover(); raised != nil {
			if failure, ok := raised.(runtime.Error); ok && strings.Contains(failure.Error(), "slice bounds out of range") {
				result = "bounds"
				return
			}
			panic(raised)
		}
	}()
	x, y, err := pointToAffine(curve, raw)
	if err != nil {
		if err.Error() == "ecdsa: public key point is the infinity" && x == nil && y == nil {
			return "infinity"
		}
		return fmt.Sprintf("unexpected error: %v, X=%v Y=%v", err, x, y)
	}
	return fmt.Sprintf("%s %s", x, y)
}

func TestGoLeanPointToAffine(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ECDSA_AFFINE_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scan := bufio.NewScanner(file)
	curves := map[string]elliptic.Curve{"224": elliptic.P224(), "256": elliptic.P256(), "384": elliptic.P384(), "521": elliptic.P521()}
	count := 0
	for scan.Scan() {
		count++
		tag, rest, ok := strings.Cut(scan.Text(), "\t")
		encoded, expected, hasExpected := strings.Cut(rest, "\t")
		if !ok || !hasExpected || curves[tag] == nil {
			t.Fatalf("malformed fixture row %q", scan.Text())
		}
		raw, err := hex.DecodeString(encoded)
		if err != nil {
			t.Fatal(err)
		}
		if got := callPointToAffine(curves[tag], raw); got != expected {
			t.Fatalf("curve=%s input=%x: Go=%q, want %q", tag, raw, got, expected)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 50432 {
		t.Fatalf("read %d inputs, want 50432", count)
	}
}
