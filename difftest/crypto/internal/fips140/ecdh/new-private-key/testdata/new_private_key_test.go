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

func TestGoLeanFipsNewPrivateKey(t *testing.T) {
	dir := os.Getenv("GOLEAN_FIPS_NEW_PRIVATE_KEY")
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
	exercisePrivateKey(t, wire, expected, P224(), 224)
	exercisePrivateKey(t, wire, expected, P256(), 256)
	exercisePrivateKey(t, wire, expected, P384(), 384)
	exercisePrivateKey(t, wire, expected, P521(), 521)
	if err := wire.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := expected.Flush(); err != nil {
		t.Fatal(err)
	}
}

func exercisePrivateKey[P Point[P]](t *testing.T, wire, expected *bufio.Writer, curve *Curve[P], bits int) {
	t.Helper()
	width := (bits + 7) / 8
	zero := make([]byte, width)
	record := func(key []byte) {
		t.Helper()
		original := bytes.Clone(key)
		valid := len(key) == width && !bytes.Equal(key, zero) && bytes.Compare(key, curve.N) < 0
		var point []byte
		if valid {
			p, err := curve.newPoint().ScalarBaseMult(key)
			if err != nil {
				t.Fatal(err)
			}
			point = p.Bytes()
		}
		fmt.Fprint(wire, bits, " ", len(key))
		for _, data := range [][]byte{key, point} {
			for _, b := range data {
				fmt.Fprint(wire, " ", b)
			}
		}
		fmt.Fprintln(wire)
		selected := *curve
		calls := 0
		selected.newPoint = func() P {
			calls++
			return curve.newPoint()
		}
		result, err := NewPrivateKey(&selected, key)
		if !bytes.Equal(key, original) {
			t.Fatal("constructor changed its input")
		}
		if !valid {
			if calls != 0 || result != nil || err == nil || err.Error() != "crypto/ecdh: invalid private key" {
				t.Fatalf("P-%d %x: rejected key got %v, %v, %d calls", bits, key, result, err, calls)
			}
			fmt.Fprintln(expected, "invalid")
			return
		}
		if calls != 1 || err != nil || result == nil || result.pub.curve != curve.curve ||
			!bytes.Equal(result.d, original) || !bytes.Equal(result.pub.q, point) {
			t.Fatalf("P-%d %x: accepted key got %v, %v, %d calls", bits, key, result, err, calls)
		}
		key[0] ^= 0xff
		if !bytes.Equal(result.d, original) {
			t.Fatal("scalar aliases caller's input")
		}
		fmt.Fprint(expected, "key ", bits, " ", len(original))
		for _, data := range [][]byte{original, point} {
			for _, b := range data {
				fmt.Fprint(expected, " ", b)
			}
		}
		fmt.Fprintln(expected)
	}
	one := make([]byte, width)
	one[width-1] = 1
	nearOrder := bytes.Clone(curve.N)
	nearOrder[width-1]--
	aboveOrder := bytes.Clone(curve.N)
	aboveOrder[width-1]++
	for _, key := range [][]byte{nil, zero, one, nearOrder, bytes.Clone(curve.N), aboveOrder, make([]byte, width+1)} {
		record(key)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 4250 {
			key := make([]byte, width)
			random.Read(key)
			switch i % 4 {
			case 0:
				key[0] = 0
			case 1:
				key = key[:width-1]
			case 2:
				copy(key, curve.N)
				key[random.Intn(width)] = byte(random.Intn(256))
			}
			record(key)
		}
	}
}
