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
	add := func(width, prec, flags int, data []byte) {
		prefix := fmt.Sprintf("%d %d %d", width, prec, flags)
		fmt.Fprint(&input, prefix)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		inputs = append(inputs, prefix+" "+hex.EncodeToString(data))
		count++
	}
	for flags := range 128 {
		for _, width := range []int{0, 1, 2, 4, 5, 6, 9} {
			for _, prec := range []int{0, 1, 2, 3} {
				for _, data := range [][]byte{nil, {0}, {0xaf, 0x10}, []byte("界"), {255, 0, 128}} {
					add(width, prec, flags, data)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := make([]byte, random.IntN(33))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			add(random.IntN(170), random.IntN(36), random.IntN(128), data)
		}
	}
	output := check.LeanRows("godiff-fmt-text-hex", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-text-hex-*")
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
	if err := os.Setenv("GOLEAN_FMT_TEXT_HEX_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/text-hex/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtTextHex", dir+"export_test.go", dir+"hex_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt hexadecimal text on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
