package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	record := func(l, r uint32, k0, k1 uint64) {
		fmt.Fprintln(&input, l, r, k0, k1)
		count++
	}
	record(0, 0, 0, 0)
	record(math.MaxUint32, math.MaxUint32, math.MaxUint64, math.MaxUint64)
	for bit := range 64 {
		record(uint32(1)<<bit, uint32(1)<<(63-bit), uint64(1)<<bit, uint64(1)<<(63-bit))
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			record(random.Uint32(), random.Uint32(), random.Uint64(), random.Uint64())
		}
	}
	dir, err := os.MkdirTemp("", "golean-des-feistel-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(dir+"/input", input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DES_FEISTEL", dir); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/des", "TestGoLeanDESFeistel", "difftest/crypto/des/feistel/testdata/feistel_test.go"); err != nil {
		return err
	}
	data, err := os.ReadFile(dir + "/expected")
	if err != nil {
		return err
	}
	expected := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(expected) != count+1 {
		return fmt.Errorf("Go produced %d result rows, want %d", len(expected)-1, count)
	}
	for i, got := range check.LeanRows("godiff-des-feistel", count, &input, dir+"/expected") {
		if got != expected[i+1] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, expected[i+1])
		}
	}
	fmt.Printf("All 512 DES Feistel table entries and %d round profiles matched\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
