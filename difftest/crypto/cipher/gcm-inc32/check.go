package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	var rows [][16]byte
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		boundaries := []uint32{0, 0xff, 0xffff, 0xffffff, 0xfffffffe, 0xffffffff}
		for i := range 17000 {
			var block [16]byte
			random.Read(block[:])
			if i < len(boundaries) {
				binary.BigEndian.PutUint32(block[12:], boundaries[i])
			}
			rows = append(rows, block)
			fields := make([]string, len(block))
			for j, b := range block {
				fields[j] = strconv.Itoa(int(b))
			}
			fmt.Fprintln(&input, strings.Join(fields, " "))
		}
	}
	f, err := os.CreateTemp("", "golean-gcm-inc32-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	for _, row := range rows {
		if _, err := f.Write(row[:]); err != nil {
			f.Close()
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_GCM_INC32", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/cipher", "TestGoLeanGCMInc32", "difftest/crypto/cipher/gcm-inc32/testdata/inc32_test.go"); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanGCMInc32", "difftest/crypto/cipher/gcm-inc32/testdata/internal_inc32_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-cipher-gcm-inc32", len(rows), &input) {
		want := rows[i]
		binary.BigEndian.PutUint32(want[12:], binary.BigEndian.Uint32(want[12:])+1)
		fields := make([]string, len(want))
		for j, b := range want {
			fields[j] = strconv.Itoa(int(b))
		}
		if expected := strings.Join(fields, ","); got != expected+"|"+expected {
			return fmt.Errorf("row %d, input %x: Lean %q, want %q", i, rows[i], got, expected)
		}
	}
	fmt.Printf("%d Go and Lean GCM counter profiles matched per package\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
