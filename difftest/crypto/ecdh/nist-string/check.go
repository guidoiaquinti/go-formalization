package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	names := []string{"", "P-256", "P-384", "P-521"}
	for value := range 256 {
		names = append(names, string([]byte{byte(value)}))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			raw := make([]byte, random.Intn(33))
			random.Read(raw)
			names = append(names, string(raw))
		}
	}
	var input bytes.Buffer
	fmt.Fprintln(&input, 0)
	for _, name := range names {
		fmt.Fprint(&input, 1)
		for i := range len(name) {
			fmt.Fprint(&input, " ", name[i])
		}
		fmt.Fprintln(&input)
	}
	fmt.Fprintln(&input, 2)
	for i, got := range check.LeanRows("godiff-ecdh-nist-string", len(names)+2, &input) {
		if i == len(names)+1 {
			if got != "singleton" {
				return fmt.Errorf("NIST curve singletons: Lean %q, want singleton", got)
			}
			continue
		}
		want := "panic"
		if i > 0 {
			var output bytes.Buffer
			fmt.Fprint(&output, "ok")
			name := names[i-1]
			for j := range len(name) {
				fmt.Fprint(&output, " ", name[j])
			}
			want = output.String()
		}
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-ecdh-nist-string-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(names)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_ECDH_NIST_NAMES", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/ecdh", "TestGoLeanNistCurveString", "difftest/crypto/ecdh/nist-string/testdata/string_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d NIST curve name profiles and all three NIST singleton profiles matched Go and Lean\n", len(names)+1)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
