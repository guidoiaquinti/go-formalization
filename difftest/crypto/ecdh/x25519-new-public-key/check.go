package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func expected(enforced int, fields []string) string {
	if enforced == 1 {
		const message = "crypto/ecdh: use of X25519 is not allowed in FIPS 140-only mode"
		return strings.Join([]string{message, message, message, message}, "|")
	}
	if len(fields) != 32 {
		const public = "crypto/ecdh: invalid public key"
		const private = "crypto/ecdh: invalid private key size"
		return strings.Join([]string{public, public, private, private}, "|")
	}
	encoding := strings.Join(fields, " ")
	present, absent := "true "+encoding, "false "+encoding
	derived := "/9" + strings.Repeat(" 0", 31) + " " + encoding
	return strings.Join([]string{present, absent, present + derived, absent + derived}, "|")
}

func compare(enforced int, keys [][]byte) error {
	var wire bytes.Buffer
	want := make([]string, len(keys))
	for i, key := range keys {
		fmt.Fprint(&wire, enforced)
		var fields []string
		for _, b := range key {
			field := strconv.Itoa(int(b))
			fmt.Fprint(&wire, " ", field)
			fields = append(fields, field)
		}
		fmt.Fprintln(&wire)
		want[i] = expected(enforced, fields)
	}
	f, err := os.CreateTemp("", "golean-x25519-new-public-key-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(keys)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	mode := "off"
	if enforced == 1 {
		mode = "only"
	}
	if err := os.Setenv("GODEBUG", "fips140="+mode); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_X25519_PUBLIC_KEYS", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/ecdh", "TestGoLeanX25519NewPublicKey", "difftest/crypto/ecdh/x25519-new-public-key/testdata/new_public_key_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-ecdh-x25519-new-public-key", len(keys), &wire) {
		if got != want[i] {
			return fmt.Errorf("mode %s, key %x: Lean %q, want %q", mode, keys[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean X25519 profiles matched per constructor and receiver with fips140=%s\n", len(keys), mode)
	return nil
}

func main() {
	keys := [][]byte{nil, make([]byte, 31), make([]byte, 32), make([]byte, 33), bytes.Repeat([]byte{0xff}, 32)}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 8500 {
			length := 32
			if i%2 == 0 {
				length = random.Intn(65)
			}
			key := make([]byte, length)
			random.Read(key)
			keys = append(keys, key)
		}
	}
	for enforced := range 2 {
		if err := compare(enforced, keys); err != nil {
			log.Fatal(err)
		}
	}
}
