package ecdh

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func checkX25519NilKey(local *PrivateKey, remote *PublicKey) (raised any) {
	defer func() { raised = recover() }()
	_, _ = x25519.ecdh(local, remote)
	return nil
}

func TestGoLeanX25519ECDH(t *testing.T) {
	dir := os.Getenv("GOLEAN_X25519_ECDH")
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
	for i, raised := range []any{
		checkX25519NilKey(nil, &PublicKey{}),
		checkX25519NilKey(&PrivateKey{}, nil),
	} {
		if _, ok := raised.(runtime.Error); !ok {
			t.Fatalf("nil profile %d: got panic %T, want runtime.Error", i, raised)
		}
		fmt.Fprintln(wire, i)
		fmt.Fprintln(expected, "panic")
	}
	record := func(receiver *x25519Curve, scalar, point [32]byte) {
		t.Helper()
		var reference [32]byte
		x25519ScalarMult(reference[:], scalar[:], point[:])
		localBytes, remoteBytes := bytes.Clone(scalar[:]), bytes.Clone(point[:])
		local := &PrivateKey{privateKey: localBytes}
		remote := &PublicKey{publicKey: remoteBytes}
		secret, err := receiver.ecdh(local, remote)
		if !bytes.Equal(localBytes, scalar[:]) || !bytes.Equal(remoteBytes, point[:]) {
			t.Fatal("exchange mutated a key")
		}
		fmt.Fprint(wire, 2)
		for _, data := range [][32]byte{scalar, point, reference} {
			for _, b := range data {
				fmt.Fprint(wire, " ", b)
			}
		}
		fmt.Fprintln(wire)
		if reference == ([32]byte{}) {
			if secret != nil || err == nil || err.Error() != "crypto/ecdh: bad X25519 remote ECDH input: low order point" {
				t.Fatalf("zero output: got %x, %v", secret, err)
			}
			fmt.Fprintln(expected, "low order")
			return
		}
		if err != nil || !bytes.Equal(secret, reference[:]) {
			t.Fatalf("exchange with point %x: got %x, %v, want %x", point, secret, err, reference)
		}
		fmt.Fprint(expected, "shared")
		for _, b := range reference {
			fmt.Fprint(expected, " ", b)
		}
		fmt.Fprintln(expected)
	}
	record(x25519, [32]byte{}, [32]byte{})
	record(nil, [32]byte{}, [32]byte{1})
	record(x25519, [32]byte{}, [32]byte{9})
	record(nil, [32]byte{0xff}, [32]byte{9})
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var scalar, point [32]byte
			random.Read(scalar[:])
			receiver := x25519
			if i%2 == 0 {
				receiver = nil
				random.Read(point[:])
			}
			record(receiver, scalar, point)
		}
	}
	if err := wire.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := expected.Flush(); err != nil {
		t.Fatal(err)
	}
}
