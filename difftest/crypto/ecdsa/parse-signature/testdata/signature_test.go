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

func TestGoLeanParseSignature(t *testing.T) {
	dir := os.Getenv("GOLEAN_ECDSA_PARSE_SIGNATURE")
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
	type pair struct{ R, S *big.Int }
	encode := func(r, s *big.Int) []byte {
		t.Helper()
		out, err := asn1.Marshal(pair{r, s})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	record := func(raw []byte) {
		t.Helper()
		original := bytes.Clone(raw)
		r, s, err := parseSignature(raw)
		if !bytes.Equal(raw, original) {
			t.Fatal("input mutated")
		}
		fmt.Fprint(wire, 0)
		for _, b := range raw {
			fmt.Fprint(wire, " ", b)
		}
		fmt.Fprintln(wire)
		var values pair
		tail, decodeErr := asn1.Unmarshal(raw, &values)
		valid := decodeErr == nil && len(tail) == 0 && values.R != nil && values.S != nil &&
			values.R.Sign() >= 0 && values.S.Sign() >= 0 && bytes.Equal(raw, encode(values.R, values.S))
		if !valid {
			if r != nil || s != nil || err == nil || err.Error() != "invalid ASN.1" {
				t.Fatalf("invalid input %x: got %x %x %v", raw, r, s, err)
			}
			fmt.Fprintln(expected, "invalid ASN.1")
			return
		}
		magnitude := func(n *big.Int) []byte {
			if n.Sign() == 0 {
				return []byte{0}
			}
			return n.Bytes()
		}
		if err != nil || !bytes.Equal(r, magnitude(values.R)) || !bytes.Equal(s, magnitude(values.S)) {
			t.Fatalf("valid input %x: got %x %x %v", raw, r, s, err)
		}
		fmt.Fprintln(expected, len(r), values.R, len(s), values.S)
	}
	for _, raw := range [][]byte{
		nil, {0x30}, {0x30, 0}, {0x30, 0x80},
		{0x30, 6, 2, 1, 0, 2, 1, 0},
		{0x30, 6, 2, 1, 0, 2, 1, 0, 0},
		{0x30, 7, 2, 2, 0, 1, 2, 1, 0},
		{0x30, 7, 2, 2, 0, 0x80, 2, 1, 0},
		{0x30, 0x81, 6, 2, 1, 0, 2, 1, 0},
		{0x30, 0x85, 1, 2, 3, 4, 5},
		encode(big.NewInt(-1), big.NewInt(2)),
		encode(new(big.Int).Lsh(big.NewInt(1), 2048), big.NewInt(2)),
	} {
		record(raw)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			a, b := make([]byte, random.Intn(80)), make([]byte, random.Intn(80))
			random.Read(a)
			random.Read(b)
			raw := encode(new(big.Int).SetBytes(a), new(big.Int).SetBytes(b))
			switch i % 5 {
			case 1:
				raw[random.Intn(len(raw))] ^= 0x80
			case 2:
				raw = raw[:random.Intn(len(raw))]
			case 3:
				raw = append(raw, 0)
			case 4:
				raw = a
			}
			record(raw)
		}
	}
	for _, writer := range []*bufio.Writer{wire, expected} {
		if err := writer.Flush(); err != nil {
			t.Fatal(err)
		}
	}
}
