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
	add := func(previous, mode int, data []byte) {
		fmt.Fprintf(&input, "%d %d", previous, mode)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	for _, previous := range []int{0, 4} {
		for mode := range 8 {
			for _, data := range [][]byte{nil, {0}, {0xff, 0x80}, []byte("EOF"), []byte("界😀")} {
				add(previous, mode, data)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := make([]byte, random.IntN(41))
			for j := range data {
				data[j] = byte(random.Uint32())
			}
			add(4*random.IntN(2), random.IntN(8), data)
		}
	}
	output := check.LeanRows("godiff-fmt-scanner-errors", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scanner-errors-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n")) {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FMT_SCANNER_ERRORS_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scanner-errors/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScannerErrors", dir+"export_test.go", dir+"errors_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt scanner error handling on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
