package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	var inputs []string
	add := func(mode, base, n, invalid, first int, data []byte) {
		prefix := fmt.Sprintf("%d %d %d %d %d", mode, base, n, invalid, first)
		fmt.Fprint(&input, prefix)
		for rest := data; len(rest) > 0; {
			r, width := utf8.DecodeRune(rest)
			if r == utf8.RuneError && width == 1 {
				r = -3
			}
			fmt.Fprintf(&input, " %d", r)
			rest = rest[width:]
		}
		input.WriteByte('\n')
		inputs = append(inputs, prefix+" "+hex.EncodeToString(data))
		count++
	}
	for mode := range 2 {
		for _, base := range []int{2, 8, 10, 16} {
			for _, first := range []int{-1, '0', '9', 'F', '_', 'x'} {
				for _, data := range [][]byte{nil, []byte("012_9F"), {0}, {255}, []byte("é"), []byte("１２")} {
					add(mode, base, 3, 0, first, data)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		alphabet := []byte("0012389_abcdefABCDEF+x")
		for range 20000 {
			data := make([]byte, random.IntN(24))
			for j := range data {
				if random.IntN(7) == 0 {
					data[j] = byte(random.Uint32())
				} else {
					data[j] = alphabet[random.IntN(len(alphabet))]
				}
			}
			base := []int{2, 8, 10, 16}[random.IntN(4)]
			n, invalid, first := random.IntN(8), 0, int(alphabet[random.IntN(len(alphabet))])
			if random.IntN(4) == 0 {
				invalid = '9'
			}
			for mode := range 2 {
				add(mode, base, n, invalid, first, data)
			}
		}
	}
	output := check.LeanRows("godiff-scanner-digits", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-scanner-digits-*")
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
	if err := os.Setenv("GOLEAN_SCANNER_DIGITS_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/text/scanner/digits/testdata/digits_test.go"
	if err := check.TestInPackage("text/scanner", "TestGoLeanScannerDigits", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched scanner digit streams on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
