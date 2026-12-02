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
	{"", "da39a3ee5e6b4b0d3255bfef95601890afd80709"},
	{"abc", "a9993e364706816aba3e25717850c26c9cd0d89d"},
	{"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789", "761c457bf73b14d27e9e9265c46f4b4dda11f940"},
	{strings.Repeat("1234567890", 8), "50abf5706a150990a08b2c5ea40fa0e585554732"},
	{strings.Repeat("a", 55), "c1c8bbdc22796e28c0e15163d20899b65621d65a"},
	{strings.Repeat("a", 56), "c2db330f6083854c99d4b5bfb6e8f29f201be699"},
}

var seeds = []int64{17, 2718, 65537}

func run() error {
	var wire, leanWire bytes.Buffer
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
			fmt.Fprint(&leanWire, len(v.message))
			for _, b := range []byte(v.message) {
				fmt.Fprint(&leanWire, " ", b)
			}
			for _, b := range prefix {
				fmt.Fprint(&leanWire, " ", b)
			}
			fmt.Fprintln(&leanWire)
			want := append(prefix, sum...)
			octets := make([]string, len(want))
			for j, b := range want {
				octets[j] = strconv.Itoa(int(b))
			}
			expected = append(expected, strings.Join(octets, ","))
		}
	}
	f, err := os.CreateTemp("", "golean-sha1-digest-constant-time-sum-*")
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
	for i, got := range check.LeanRows("godiff-sha1-digest-constant-time-sum", len(expected), &leanWire) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	if err := os.Setenv("GOLEAN_SHA1_DIGEST_CONSTANT_TIME_SUM", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("crypto/sha1", "TestGoLeanSHA1DigestConstantTimeSum", "difftest/crypto/sha1/digest-constant-time-sum/testdata/sum_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
