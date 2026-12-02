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

type operands struct{ A, B []byte }

func profiles() []operands {
	cases := []operands{
		{nil, nil}, {nil, []byte{0}}, {make([]byte, 73), make([]byte, 73)},
		{make([]byte, 74), make([]byte, 73)},
	}
	for size := 1; size <= 72; size++ {
		zero := make([]byte, size)
		full := bytes.Repeat([]byte{0xff}, size)
		cases = append(cases, operands{zero, zero}, operands{zero, full}, operands{full, zero})
		for pos := range size {
			high := bytes.Clone(zero)
			high[pos] = 1
			low := bytes.Clone(full)
			clear(low[:pos+1])
			cases = append(cases, operands{low, high}, operands{high, low})
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			a := make([]byte, 1+random.Intn(72))
			random.Read(a)
			b := bytes.Clone(a)
			switch i % 4 {
			case 0:
				random.Read(b)
			case 1:
				b[random.Intn(len(b))] ^= 1
			case 2:
				b = b[:len(b)-1]
			}
			cases = append(cases, operands{a, b})
		}
	}
	return cases
}

func run() error {
	cases := profiles()
	var wire bytes.Buffer
	for _, p := range cases {
		fmt.Fprint(&wire, len(p.A))
		for _, operand := range [][]byte{p.A, p.B} {
			for _, b := range operand {
				fmt.Fprint(&wire, " ", b)
			}
		}
		fmt.Fprintln(&wire)
	}
	for i, got := range check.LeanRows("godiff-fips-ecdh-is-less", len(cases), &wire) {
		p := cases[i]
		var want string
		switch {
		case len(p.A) != len(p.B):
			want = "crypto/ecdh: internal error: mismatched isLess inputs"
		case len(p.A) > 72:
			want = "crypto/ecdh: internal error: isLess input too large"
		default:
			want = strconv.FormatBool(bytes.Compare(p.A, p.B) < 0)
		}
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q for %x and %x", i, got, want, p.A, p.B)
		}
	}
	f, err := os.CreateTemp("", "golean-fips-ecdh-is-less-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(cases)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_FIPS_ECDH_IS_LESS", f.Name()); err != nil {
		return err
	}
	test := check.TestInPackage
	if check.SourceFallback() {
		test = check.TestInPackageWithoutIntrinsics
	}
	if err := test("crypto/internal/fips140/ecdh", "TestGoLeanIsLess",
		"difftest/crypto/internal/fips140/ecdh/is-less/testdata/is_less_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean FIPS ECDH comparison profiles matched (intrinsics disabled: %t)\n", len(cases), check.SourceFallback())
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
