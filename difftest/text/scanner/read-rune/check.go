package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	var inputs []string
	add := func(steps, chunk, fail, token int, data []byte) {
		prefix := fmt.Sprintf("%d %d %d %d", steps, chunk, fail, token)
		fmt.Fprint(&input, prefix)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		inputs = append(inputs, prefix+" "+hex.EncodeToString(data))
		count++
	}
	for _, chunk := range []int{1, 2, 3, 1024} {
		for _, token := range []int{-1, 0} {
			for fail := range 2 {
				for _, data := range [][]byte{nil, {0}, {0xef, 0xbb}, []byte("a\n\r界😀"), {0xff, 0x80, 0xe2, 'b'}} {
					add(12, chunk, fail, token, data)
				}
			}
		}
	}
	boundary := append(bytes.Repeat([]byte{'a'}, 1023), []byte("😀\nZ")...)
	add(1029, 1024, 0, 0, boundary)
	add(1029, 1024, 1, -1, boundary)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := make([]byte, random.IntN(22))
			for j := range data {
				data[j] = []byte{0, 10, byte(random.Uint32()), byte(random.Uint32())}[random.IntN(4)]
			}
			add(random.IntN(25), 1+random.IntN(12), random.IntN(2), random.IntN(2)-1, data)
		}
	}
	output := check.LeanRows("godiff-scanner-read-rune", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-scanner-read-rune-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range inputs {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_SCANNER_READ_RUNE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/text/scanner/read-rune/testdata/read_rune_test.go"
	if err := check.TestInPackage("text/scanner", "TestGoLeanScannerReadRune", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched scanner rune reader on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
