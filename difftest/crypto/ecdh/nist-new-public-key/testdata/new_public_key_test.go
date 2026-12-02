package ecdh

import (
	"bufio"
	"bytes"
	"crypto/internal/fips140/ecdh"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestGoLeanNistNewPublicKey(t *testing.T) {
	dir := os.Getenv("GOLEAN_NIST_NEW_PUBLIC_KEY")
	input, err := os.Create(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	output, err := os.Create(filepath.Join(dir, "output"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	wire, expected := bufio.NewWriter(input), bufio.NewWriter(output)
	rejected := errors.New("callback rejected key")
	token := new(ecdh.PublicKey)
	record := func(mode int, key []byte) {
		t.Helper()
		original := bytes.Clone(key)
		calls := 0
		curve := &nistCurve{
			newPublicKey: func(data []byte) (*ecdh.PublicKey, error) {
				calls++
				if !bytes.Equal(data, original) || len(data) == 0 || &data[0] != &key[0] {
					t.Fatal("backend did not receive caller's input slice")
				}
				if mode == 1 {
					return token, rejected
				}
				if mode == 2 {
					data[0] ^= 0xff
				}
				return token, nil
			},
		}
		result, err := curve.NewPublicKey(key)
		fmt.Fprint(wire, mode)
		for _, b := range original {
			fmt.Fprint(wire, " ", b)
		}
		fmt.Fprintln(wire)
		switch {
		case len(original) == 0 || original[0] != 4:
			if calls != 0 || result != nil || err == nil || err.Error() != "crypto/ecdh: invalid public key" {
				t.Fatalf("invalid marker: result %v, error %v, calls %d", result, err, calls)
			}
			fmt.Fprintln(expected, "crypto/ecdh: invalid public key")
		case mode == 1:
			if calls != 1 || result != nil || err != rejected {
				t.Fatalf("rejected callback: result %v, error %v, calls %d", result, err, calls)
			}
			fmt.Fprintln(expected, "callback rejected key")
		default:
			if calls != 1 || err != nil || result == nil || result.curve != curve ||
				result.fips != token || !bytes.Equal(result.publicKey, original) {
				t.Fatalf("accepted callback: result %v, error %v, calls %d", result, err, calls)
			}
			key[0] ^= 1
			if !bytes.Equal(result.publicKey, original) {
				t.Fatal("result aliases caller's input")
			}
			fmt.Fprint(expected, "key")
			for _, b := range original {
				fmt.Fprint(expected, " ", b)
			}
			fmt.Fprintln(expected)
		}
	}
	record(0, nil)
	record(0, []byte{0})
	record(1, []byte{2, 0})
	record(0, []byte{4})
	record(1, []byte{4, 0})
	record(2, []byte{4, 0})
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key := make([]byte, 1+random.Intn(135))
			random.Read(key)
			if i%2 == 0 {
				key[0] = 4
			}
			record(i%3, key)
		}
	}
	for i, curve := range []Curve{P256(), P384(), P521()} {
		scalar := make([]byte, []int{32, 48, 66}[i])
		scalar[len(scalar)-1] = 1
		private, err := curve.NewPrivateKey(scalar)
		if err != nil {
			t.Fatal(err)
		}
		encoding := private.PublicKey().Bytes()
		public, err := curve.NewPublicKey(encoding)
		if err != nil || public == nil || !public.Equal(private.PublicKey()) {
			t.Fatalf("valid point for %v rejected: %v", curve, err)
		}
		for _, invalid := range [][]byte{{0}, {2}, encoding[:len(encoding)-1]} {
			if result, err := curve.NewPublicKey(invalid); result != nil || err == nil {
				t.Fatalf("invalid point for %v accepted", curve)
			}
		}
	}
	if err := wire.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := expected.Flush(); err != nil {
		t.Fatal(err)
	}
}
