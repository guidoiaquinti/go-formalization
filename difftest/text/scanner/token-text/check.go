package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	add := func(start, stop, seed, length int, saved []byte) {
		fmt.Fprintf(&input, "%d %d %d %d", start, stop, seed, length)
		for _, b := range saved {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	for _, start := range []int{-1, 0, 1, 1024, 1025} {
		for _, stop := range []int{-1, 0, 1, 1024, 1025} {
			for _, saved := range [][]byte{nil, {0, 255}} {
				add(start, stop, 255, 1025, saved)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			saved := make([]byte, random.IntN(10))
			for i := range saved {
				saved[i] = byte(random.Uint32())
			}
			length := random.IntN(32)
			add(random.IntN(length+2)-1, random.IntN(length+2)-1, random.IntN(256), length, saved)
		}
	}
	rows := bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n"))
	output := check.LeanRows("godiff-scanner-token-text", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-scanner-token-text-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range rows {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_SCANNER_TOKEN_TEXT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/text/scanner/token-text/testdata/token_text_test.go"
	if err := check.TestInPackage("text/scanner", "TestGoLeanScannerTokenText", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched Scanner.TokenText on %d states\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
