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
	add := func(dot, floats, first int, data []byte) {
		prefix := fmt.Sprintf("%d %d %d", dot, floats, first)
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
	for floats := range 2 {
		for _, text := range []string{"0", "1", "089", "0x", "0o", "0b", "0b2", "0X_F", "0x.1", "0x1P-3", "0O1E0", "0b1.0", "1p", "1e+", "1__2", "1.2_", "1.2e-3", "0_9", "010.4", "0x1_é", "2\xff"} {
			add(0, floats, int(text[0]), []byte(text[1:]))
			add(1, floats, int(text[0]), []byte(text[1:]))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		alphabet := []byte("0012389_abcdefABCDEFpP+-.ox")
		prefixes := []string{"", "x", "X", "o", "O", "b", "B"}
		for range 20000 {
			var data []byte
			first := int('0') + random.IntN(10)
			if random.IntN(2) == 0 {
				first = '0'
				data = []byte(prefixes[random.IntN(len(prefixes))])
			}
			for range random.IntN(20) {
				if random.IntN(8) == 0 {
					data = append(data, byte(random.Uint32()))
				} else {
					data = append(data, alphabet[random.IntN(len(alphabet))])
				}
			}
			add(random.IntN(2), random.IntN(2), first, data)
		}
	}
	output := check.LeanRows("godiff-scanner-scan-number", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-scanner-scan-number-*")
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
	if err := os.Setenv("GOLEAN_SCANNER_SCAN_NUMBER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/text/scanner/scan-number/testdata/scan_number_test.go"
	if err := check.TestInPackage("text/scanner", "TestGoLeanScannerScanNumber", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched scanner numeric literals on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
