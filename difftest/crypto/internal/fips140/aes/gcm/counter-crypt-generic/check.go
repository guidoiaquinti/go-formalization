package main

import (
	"bytes"
	"crypto/aes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Counter, Final [16]byte
	Src, Out       []byte
	Short          bool
}

func number(data []byte) *big.Int { return new(big.Int).SetBytes(data) }

func run() error {
	block, err := aes.NewCipher(make([]byte, 16))
	if err != nil {
		return err
	}
	var input bytes.Buffer
	var rows []fixture
	record := func(counter [16]byte, src []byte, outSize int) {
		row := fixture{Counter: counter, Final: counter, Src: src, Out: bytes.Repeat([]byte{0xa5}, outSize)}
		fmt.Fprint(&input, number(counter[:]), " ", outSize, " ", len(src), " ", number(src))
		for offset := 0; offset < len(src); offset += 16 {
			ctr := row.Final
			var mask [16]byte
			binary.BigEndian.PutUint32(row.Final[12:], binary.BigEndian.Uint32(ctr[12:])+1)
			block.Encrypt(mask[:], ctr[:])
			fmt.Fprint(&input, " ", number(ctr[:]), " ", number(mask[:]))
			end := min(offset+16, len(src))
			if end > outSize {
				row.Short = true
				break
			}
			for i := offset; i < end; i++ {
				row.Out[i] = src[i] ^ mask[i-offset]
			}
		}
		fmt.Fprintln(&input)
		rows = append(rows, row)
	}
	for _, size := range []int{0, 1, 15, 16, 17, 31, 32, 33} {
		for _, outSize := range []int{0, 15, 16, 17, 32, 34} {
			record([16]byte{0x42, 12: 0xff, 13: 0xff, 14: 0xff, 15: 0xff}, bytes.Repeat([]byte{0x6a}, size), outSize)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			var counter [16]byte
			random.Read(counter[:])
			src := make([]byte, random.Intn(65))
			random.Read(src)
			record(counter, src, random.Intn(len(src)+5))
		}
	}
	for i, got := range check.LeanRows("godiff-fips-gcm-counter", len(rows), &input) {
		row := rows[i]
		want := fmt.Sprintf("%t %s %s", row.Short, number(row.Out), number(row.Final[:]))
		if got != want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-gcm-counter-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_FIPS_GCM_COUNTER", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes/gcm", "TestGoLeanFIPSGCMCounter",
		"difftest/crypto/internal/fips140/aes/gcm/counter-crypt-generic/testdata/counter_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d Go and Lean GCM counter encryption profiles matched\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
