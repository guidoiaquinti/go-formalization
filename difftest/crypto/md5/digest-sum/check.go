package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type vector struct {
	message, checksum string
}

var vectors = []vector{
	{"", "d41d8cd98f00b204e9800998ecf8427e"},
	{"abc", "900150983cd24fb0d6963f7d28e17f72"},
	{"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789", "d174ab98d277d9f5a5611c2c9f419d9f"},
	{strings.Repeat("1234567890", 8), "57edf4a22be3c955ac49da2e2107b67a"},
}

var seeds = []int64{17, 2718, 65537}

func run() error {
	var wire bytes.Buffer
	var expected []string
	for _, seed := range seeds {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			v := vectors[i%len(vectors)]
			sum, err := hex.DecodeString(v.checksum)
			if err != nil {
				return err
			}
			prefix := make([]byte, i%79)
			if _, err := random.Read(prefix); err != nil {
				return err
			}
			fmt.Fprint(&wire, len(v.message))
			for _, b := range append(sum, prefix...) {
				fmt.Fprint(&wire, " ", b)
			}
			fmt.Fprintln(&wire)
			want := append(prefix, sum...)
			octets := make([]string, len(want))
			for j, b := range want {
				octets[j] = strconv.Itoa(int(b))
			}
			expected = append(expected, strings.Join(octets, ","))
		}
	}
	f, err := os.CreateTemp("", "golean-md5-digest-sum-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(wire.Bytes())
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	for i, got := range check.LeanRows("godiff-md5-digest-sum", len(expected), &wire) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	if err := os.Setenv("GOLEAN_MD5_DIGEST_SUM", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/md5", "TestGoLeanMD5DigestSum", "difftest/crypto/md5/digest-sum/testdata/sum_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
