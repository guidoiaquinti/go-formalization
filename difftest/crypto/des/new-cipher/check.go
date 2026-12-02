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
		return "prohibited|prohibited"
	}
	size := fmt.Sprintf("size %d", len(fields))
	switch len(fields) {
	case 8:
		return "initialized " + strings.Join(fields, " ") + "|" + size
	case 24:
		return size + "|initialized " + strings.Join(fields[:8], " ") + "/" +
			strings.Join(fields[8:16], " ") + "/" + strings.Join(fields[16:], " ")
	default:
		return size + "|" + size
	}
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
	f, err := os.CreateTemp("", "golean-des-new-cipher-*")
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
	if err := os.Setenv("GOLEAN_DES_CIPHER_KEYS", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/des", "TestGoLeanDESNewCipher", "difftest/crypto/des/new-cipher/testdata/new_cipher_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-des-new-cipher", len(keys), &wire) {
		if got != want[i] {
			return fmt.Errorf("mode %s, key %x: Lean %q, want %q", mode, keys[i], got, want[i])
		}
	}
	fmt.Printf("%d Go and Lean DES constructor profiles matched per constructor with fips140=%s\n", len(keys), mode)
	return nil
}

func main() {
	keys := [][]byte{
		nil, make([]byte, 7), make([]byte, 8), make([]byte, 9), bytes.Repeat([]byte{0xff}, 8),
		make([]byte, 23), make([]byte, 24), make([]byte, 25), []byte("12345678abcdefghABCDEFGH"),
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 8500 {
			length := 8
			switch i % 3 {
			case 0:
				length = random.Intn(33)
			case 1:
				length = 24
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
