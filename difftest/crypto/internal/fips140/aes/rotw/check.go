package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	words := []uint32{0, ^uint32(0), 0x01234567, 0x89abcdef}
	for lane := range 4 {
		for value := range 256 {
			words = append(words, uint32(value)<<(8*lane))
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			words = append(words, random.Uint32())
		}
	}

	fixture, err := os.CreateTemp("", "golean-aes-rotw-*")
	if err != nil {
		return err
	}
	defer os.Remove(fixture.Name())
	var input, pairs bytes.Buffer
	expected := make([]string, len(words))
	for i, word := range words {
		var data [4]byte
		binary.BigEndian.PutUint32(data[:], word)
		rotated := [4]byte{data[1], data[2], data[3], data[0]}
		expected[i] = strconv.FormatUint(uint64(binary.BigEndian.Uint32(rotated[:])), 10)
		fmt.Fprintln(&input, word)
		fmt.Fprintln(&pairs, word, expected[i])
	}
	_, writeErr := pairs.WriteTo(fixture)
	closeErr := fixture.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_AES_ROTW", fixture.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanAESRotw", "difftest/crypto/internal/fips140/aes/rotw/testdata/rotw_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-aes-rotw", len(words), &input) {
		if got != expected[i] {
			return fmt.Errorf("word %#08x: Lean %s, want %s", words[i], got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean AES word rotations matched\n", len(words))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
