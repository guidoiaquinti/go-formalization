package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	LeftCurve, RightCurve int
	Left, Right           []byte
}

func run() error {
	rows := []fixture{{}, {0, 1, nil, nil}, {6, 7, []byte{1}, []byte{1}}}
	for _, size := range []int{1, 32, 65, 97, 133} {
		a := make([]byte, size)
		b := bytes.Clone(a)
		b[size-1] = 1
		rows = append(rows, fixture{1, 1, a, bytes.Clone(a)}, fixture{1, 1, a, b}, fixture{1, 1, a, b[:size-1]})
	}
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			a := make([]byte, 1+r.Intn(133))
			r.Read(a)
			b := bytes.Clone(a)
			ac := r.Intn(8)
			bc := ac
			switch i % 4 {
			case 1:
				b[r.Intn(len(b))] ^= 1
			case 2:
				b = b[:len(b)-1]
			case 3:
				bc = (ac + 1) % 8
			}
			rows = append(rows, fixture{ac, bc, a, b})
		}
	}
	var wire bytes.Buffer
	fmt.Fprint(&wire, "0\n1\n2\n3\n")
	expected := []string{"false", "panic", "panic", "false"}
	for _, row := range rows {
		fmt.Fprint(&wire, 4, " ", row.LeftCurve, " ", row.RightCurve, " ", len(row.Left))
		for _, data := range [][]byte{row.Left, row.Right} {
			for _, b := range data {
				fmt.Fprint(&wire, " ", b)
			}
		}
		fmt.Fprintln(&wire)
		expected = append(expected, strconv.FormatBool(row.LeftCurve == row.RightCurve && bytes.Equal(row.Left, row.Right)))
	}
	f, err := os.CreateTemp("", "golean-ecdh-public-equal-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_ECDH_PUBLIC_EQUAL", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/ecdh", "TestGoLeanPublicKeyEqual", "difftest/crypto/ecdh/public-key-equal/testdata/equal_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-ecdh-public-key-equal", len(expected), &wire) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean ECDH key equality profiles matched per method\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
