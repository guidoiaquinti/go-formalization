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

type fixture struct {
	Current, Input []byte
}

func run() error {
	rows := []fixture{{Current: make([]byte, 16)}}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			size := 16
			inputSize := size
			if i%2 == 1 {
				inputSize = random.Intn(33)
			}
			row := fixture{make([]byte, size), make([]byte, inputSize)}
			random.Read(row.Current)
			random.Read(row.Input)
			rows = append(rows, row)
		}
	}
	f, err := os.CreateTemp("", "golean-cbc-set-iv-*")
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
	if err := os.Setenv("GOLEAN_AES_CBC_ENCRYPTER_IV", f.Name()); err != nil {
		return err
	}
	if err := check.TestInPackage("crypto/internal/fips140/aes", "TestGoLeanCBCEncrypterSetIV", "difftest/crypto/internal/fips140/aes/cbc-encrypter-set-iv/testdata/set_iv_test.go"); err != nil {
		return err
	}
	var wire bytes.Buffer
	for _, row := range rows {
		fmt.Fprint(&wire, len(row.Current))
		for _, data := range [][]byte{row.Current, row.Input} {
			for _, b := range data {
				fmt.Fprint(&wire, " ", b)
			}
		}
		fmt.Fprintln(&wire)
	}
	for i, got := range check.LeanRows("godiff-fips-aes-cbc-encrypter-set-iv", len(rows), &wire) {
		row := rows[i]
		status, data := "ok|", row.Input
		if len(row.Current) != len(row.Input) {
			status, data = "panic|", row.Current
		}
		octets := make([]string, len(data))
		for j, b := range data {
			octets[j] = strconv.Itoa(int(b))
		}
		if want := status + strings.Join(octets, ","); got != want+";"+want {
			return fmt.Errorf("row %d: Lean %q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d Go and Lean CBC IV profiles matched per method\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
