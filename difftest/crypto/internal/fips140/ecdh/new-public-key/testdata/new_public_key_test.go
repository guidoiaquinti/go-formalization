package ecdh

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestGoLeanFipsNewPublicKey(t *testing.T) {
	dir := os.Getenv("GOLEAN_FIPS_NEW_PUBLIC_KEY")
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
	exercisePublicKey(t, wire, expected, P224(), 224)
	exercisePublicKey(t, wire, expected, P256(), 256)
	exercisePublicKey(t, wire, expected, P384(), 384)
	exercisePublicKey(t, wire, expected, P521(), 521)
	if err := wire.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := expected.Flush(); err != nil {
		t.Fatal(err)
	}
}

func exercisePublicKey[P Point[P]](t *testing.T, wire, expected *bufio.Writer, curve *Curve[P], bits int) {
	t.Helper()
	width := (bits + 7) / 8
	scalar := make([]byte, width)
	scalar[width-1] = 1
	point, err := curve.newPoint().ScalarBaseMult(scalar)
	if err != nil {
		t.Fatal(err)
	}
	generator := point.Bytes()
	errorIDs := map[string]int{}
	record := func(key []byte) {
		t.Helper()
		original := bytes.Clone(key)
		var parseErr error
		badMarker := len(key) == 0 || key[0] != 4
		if !badMarker {
			_, parseErr = curve.newPoint().SetBytes(key)
		}
		status := 0
		if parseErr != nil {
			status = errorIDs[parseErr.Error()]
			if status == 0 {
				status = len(errorIDs) + 1
				errorIDs[parseErr.Error()] = status
			}
		}
		fmt.Fprint(wire, bits, " ", status)
		for _, b := range key {
			fmt.Fprint(wire, " ", b)
		}
		fmt.Fprintln(wire)
		selected := *curve
		calls := 0
		selected.newPoint = func() P {
			calls++
			return curve.newPoint()
		}
		result, err := NewPublicKey(&selected, key)
		if !bytes.Equal(key, original) {
			t.Fatal("constructor changed its input")
		}
		switch {
		case badMarker:
			if calls != 0 || result != nil || err == nil || err.Error() != "crypto/ecdh: invalid public key" {
				t.Fatalf("P-%d %x: marker guard got %v, %v, %d calls", bits, key, result, err, calls)
			}
			fmt.Fprintln(expected, "crypto/ecdh: invalid public key")
		case parseErr != nil:
			if calls != 1 || result != nil || err == nil || err.Error() != parseErr.Error() {
				t.Fatalf("P-%d %x: parser rejection got %v, %v, %d calls, want %v", bits, key, result, err, calls, parseErr)
			}
			fmt.Fprintln(expected, "parser", status)
		default:
			if calls != 1 || err != nil || result == nil || result.curve != curve.curve || !bytes.Equal(result.q, original) {
				t.Fatalf("P-%d %x: accepted point got %v, %v, %d calls", bits, key, result, err, calls)
			}
			key[0] ^= 0xff
			if !bytes.Equal(result.q, original) {
				t.Fatal("result aliases caller's input")
			}
			fmt.Fprint(expected, "key ", bits)
			for _, b := range original {
				fmt.Fprint(expected, " ", b)
			}
			fmt.Fprintln(expected)
		}
	}
	invalidCoordinate := bytes.Repeat([]byte{0xff}, 1+2*width)
	invalidCoordinate[0] = 4
	offCurve := make([]byte, 1+2*width)
	offCurve[0] = 4
	for _, key := range [][]byte{nil, {0}, {2}, {4}, bytes.Clone(generator), invalidCoordinate, offCurve} {
		record(key)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 4250 {
			var key []byte
			switch i % 4 {
			case 0:
				key = bytes.Clone(generator)
			case 1:
				key = bytes.Clone(generator)
				key[1+random.Intn(len(key)-1)] ^= byte(1 + random.Intn(255))
			case 2:
				key = make([]byte, 1+random.Intn(2*width+2))
				random.Read(key)
				key[0] = 4
			default:
				key = make([]byte, 1+random.Intn(2*width+2))
				random.Read(key)
			}
			record(key)
		}
	}
}
