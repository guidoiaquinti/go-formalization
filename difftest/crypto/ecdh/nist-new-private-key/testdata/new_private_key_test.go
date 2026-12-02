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

func TestGoLeanNistNewPrivateKey(t *testing.T) {
	dir := os.Getenv("GOLEAN_NIST_NEW_PRIVATE_KEY")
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
	scalar := [32]byte{31: 1}
	backend, err := ecdh.NewPrivateKey(ecdh.P256(), scalar[:])
	if err != nil {
		t.Fatal(err)
	}
	rejected := errors.New("callback rejected key")
	record := func(mode int, key []byte) {
		t.Helper()
		original := bytes.Clone(key)
		calls := 0
		curve := &nistCurve{
			newPrivateKey: func(data []byte) (*ecdh.PrivateKey, error) {
				calls++
				if !bytes.Equal(data, original) || (len(data) > 0 && &data[0] != &key[0]) {
					t.Fatal("parser did not receive caller's input slice")
				}
				if mode == 1 {
					return backend, rejected
				}
				if mode == 2 && len(data) > 0 {
					data[0] ^= 0xff
				}
				return backend, nil
			},
		}
		result, err := curve.NewPrivateKey(key)
		fmt.Fprint(wire, mode)
		for _, b := range original {
			fmt.Fprint(wire, " ", b)
		}
		fmt.Fprintln(wire)
		if calls != 1 {
			t.Fatalf("parser called %d times, want one", calls)
		}
		if mode == 1 {
			if result != nil || err != rejected {
				t.Fatalf("parser error changed: key %v, err %v", result, err)
			}
			fmt.Fprintln(expected, "callback rejected key")
			return
		}
		after := bytes.Clone(original)
		if mode == 2 && len(after) > 0 {
			after[0] ^= 0xff
		}
		pub := backend.PublicKey()
		if err != nil || result == nil || result.curve != curve || result.fips != backend ||
			!bytes.Equal(result.privateKey, after) || result.publicKey == nil ||
			result.publicKey.curve != curve || result.publicKey.fips != pub ||
			!bytes.Equal(result.publicKey.publicKey, pub.Bytes()) {
			t.Fatalf("constructor changed encoding, curve, backend key or derived public key, err %v", err)
		}
		if len(key) > 0 {
			key[0] ^= 1
			if !bytes.Equal(result.privateKey, after) {
				t.Fatal("result aliases caller's input")
			}
		}
		fmt.Fprint(expected, "key 7 11")
		for _, b := range after {
			fmt.Fprint(expected, " ", b)
		}
		fmt.Fprintln(expected)
	}
	record(0, nil)
	record(1, nil)
	record(2, nil)
	record(0, []byte{0})
	record(1, []byte{0})
	record(2, []byte{0})
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			key := make([]byte, random.Intn(69))
			random.Read(key)
			record(i%3, key)
		}
	}
	for i, curve := range []Curve{P256(), P384(), P521()} {
		scalar := make([]byte, []int{32, 48, 66}[i])
		scalar[len(scalar)-1] = 1
		key, err := curve.NewPrivateKey(scalar)
		if err != nil || key == nil || !bytes.Equal(key.Bytes(), scalar) || key.PublicKey() == nil {
			t.Fatalf("valid scalar for %v rejected: %v", curve, err)
		}
		for _, invalid := range [][]byte{nil, scalar[1:], make([]byte, len(scalar))} {
			if result, err := curve.NewPrivateKey(invalid); result != nil || err == nil {
				t.Fatalf("invalid scalar for %v accepted", curve)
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
