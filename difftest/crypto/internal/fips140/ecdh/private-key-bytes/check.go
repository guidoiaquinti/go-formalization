package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	type profile struct {
		Bytes  []byte
		Spare  int
		Offset int
	}
	var cases []profile
	for _, size := range []int{0, 1, 28, 32, 48, 66, 72, 133} {
		for _, spare := range []int{0, 4} {
			cases = append(cases, profile{bytes.Repeat([]byte{0xa5}, size), spare, 1})
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			raw := make([]byte, random.Intn(161))
			random.Read(raw)
			cases = append(cases, profile{raw, random.Intn(9), random.Intn(5)})
		}
	}
	var wire bytes.Buffer
	fmt.Fprintln(&wire, "0\n1")
	want := []string{"panic", "nil"}
	for _, p := range cases {
		var desc bytes.Buffer
		fmt.Fprintf(&desc, "%d %d", len(p.Bytes)+p.Spare, p.Offset)
		for _, b := range p.Bytes {
			fmt.Fprintf(&desc, " %d", b)
		}
		fmt.Fprintln(&wire, "2", desc.String())
		want = append(want, "slice "+desc.String())
	}
	for i, got := range check.LeanRows("godiff-fips-ecdh-private-key-bytes", len(want), &wire) {
		if got != want[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	dir, err := os.MkdirTemp("", "golean-fips-ecdh-bytes-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles.gob")
	var contents bytes.Buffer
	if err := gob.NewEncoder(&contents).Encode(cases); err != nil {
		return err
	}
	if err := os.WriteFile(path, contents.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FIPS_ECDH_BYTES", path); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/ecdh", "TestGoLeanKeyBytes",
		"difftest/crypto/internal/fips140/ecdh/private-key-bytes/testdata/bytes_test.go"); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/ecdsa", "TestGoLeanKeyBytes",
		"difftest/crypto/internal/fips140/ecdh/private-key-bytes/testdata/ecdsa_bytes_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean FIPS key slice profiles matched per accessor\n", len(want))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
