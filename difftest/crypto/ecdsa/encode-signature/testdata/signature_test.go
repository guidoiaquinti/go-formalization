package ecdsa

import (
	"bufio"
	"bytes"
	"encoding/asn1"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestGoLeanEncodeSignature(t *testing.T) {
	dir := os.Getenv("GOLEAN_ECDSA_ENCODE_SIGNATURE")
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
	record := func(r, s []byte) {
		t.Helper()
		originalR, originalS := bytes.Clone(r), bytes.Clone(s)
		got, err := encodeSignature(r, s)
		if !bytes.Equal(r, originalR) || !bytes.Equal(s, originalS) {
			t.Fatal("input mutated")
		}
		fmt.Fprint(wire, len(r))
		for _, component := range [][]byte{r, s} {
			for _, b := range component {
				fmt.Fprint(wire, " ", b)
			}
		}
		fmt.Fprintln(wire)
		first, second := new(big.Int).SetBytes(r), new(big.Int).SetBytes(s)
		if first.Sign() == 0 || second.Sign() == 0 {
			if err == nil || err.Error() != "invalid integer" || got != nil {
				t.Fatalf("zero component: got %x, %v", got, err)
			}
			fmt.Fprintln(expected, "invalid integer")
			return
		}
		want, marshalErr := asn1.Marshal(struct{ R, S *big.Int }{first, second})
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("r=%x s=%x: got %x, %v, want %x", r, s, got, err, want)
		}
		for i, b := range want {
			if i != 0 {
				fmt.Fprint(expected, " ")
			}
			fmt.Fprint(expected, b)
		}
		fmt.Fprintln(expected)
	}
	for _, r := range [][]byte{nil, {0, 0}, {0, 0x80}, {0x7f}, {0x01}} {
		for _, s := range [][]byte{nil, {0}, {0, 0xff}, bytes.Repeat([]byte{1}, 122), bytes.Repeat([]byte{0x80}, 255)} {
			record(r, s)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		next := func() []byte {
			raw := make([]byte, random.Intn(80))
			random.Read(raw)
			clear(raw[:min(len(raw), random.Intn(5))])
			return raw
		}
		for range 17000 {
			record(next(), next())
		}
	}
	for _, writer := range []*bufio.Writer{wire, expected} {
		if err := writer.Flush(); err != nil {
			t.Fatal(err)
		}
	}
}
