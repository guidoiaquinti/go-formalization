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

	"golang.org/x/crypto/cryptobyte"
)

func TestGoLeanASN1Integer(t *testing.T) {
	dir := os.Getenv("GOLEAN_ECDSA_ASN1_INT")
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
	record := func(raw []byte) {
		t.Helper()
		original := bytes.Clone(raw)
		builder := cryptobyte.NewBuilder([]byte{0xa5})
		addASN1IntBytes(builder, raw)
		got, err := builder.Bytes()
		if !bytes.Equal(raw, original) {
			t.Fatal("input mutated")
		}
		fmt.Fprint(wire, 0)
		for _, b := range original {
			fmt.Fprint(wire, " ", b)
		}
		fmt.Fprintln(wire)
		n := new(big.Int).SetBytes(original)
		if n.Sign() == 0 {
			if err == nil || err.Error() != "invalid integer" || got != nil {
				t.Fatalf("zero input: got %x, %v", got, err)
			}
			fmt.Fprintln(expected, "invalid integer")
			return
		}
		want, marshalErr := asn1.Marshal(n)
		if marshalErr != nil {
			t.Fatal(marshalErr)
		}
		if err != nil || !bytes.Equal(got, append([]byte{0xa5}, want...)) {
			t.Fatalf("input %x: got %x, %v, want prefix and %x", original, got, err, want)
		}
		for i, b := range want {
			if i != 0 {
				fmt.Fprint(expected, " ")
			}
			fmt.Fprint(expected, b)
		}
		fmt.Fprintln(expected)
	}
	record(nil)
	for _, size := range []int{1, 2, 126, 127, 128, 255, 256} {
		for _, head := range []byte{0, 1, 0x7f, 0x80} {
			record(bytes.Repeat([]byte{head}, size))
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			raw := make([]byte, random.Intn(80))
			random.Read(raw)
			clear(raw[:random.Intn(len(raw)+1)])
			record(raw)
		}
	}
	for _, writer := range []*bufio.Writer{wire, expected} {
		if err := writer.Flush(); err != nil {
			t.Fatal(err)
		}
	}
}
