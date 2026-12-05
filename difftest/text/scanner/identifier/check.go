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
	add := func(mode, custom int, ch int32, index int, data []byte) {
		prefix := fmt.Sprintf("%d %d %d %d", mode, custom, ch, index)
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
		for custom := range 3 {
			for _, ch := range []int32{-1, 0, '_', 'A', '9', 'é', '九', '９', 0x10ffff, 0x110000} {
				for _, index := range []int{-1, 0, 1, 3} {
					add(mode, custom, ch, index, []byte("a九９-é\x00\xff"))
				}
			}
			add(mode, custom, -1, 0, nil)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		alphabet := []rune("ab九é☃３9_-.́ह𝟡")
		for range 20000 {
			var data []byte
			for range random.IntN(22) {
				if random.IntN(7) == 0 {
					data = append(data, byte(random.Uint32()))
				} else {
					data = utf8.AppendRune(data, alphabet[random.IntN(len(alphabet))])
				}
			}
			ch := int32(random.Uint32())
			switch random.IntN(3) {
			case 0:
				ch = int32(random.IntN(0x110000))
			case 1:
				ch = alphabet[random.IntN(len(alphabet))]
			}
			custom, index := random.IntN(3), random.IntN(10)-4
			for mode := range 2 {
				add(mode, custom, ch, index, data)
			}
		}
	}
	output := check.LeanRows("godiff-scanner-identifier", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-scanner-identifier-*")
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
	if err := os.Setenv("GOLEAN_SCANNER_IDENTIFIER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/text/scanner/identifier/testdata/identifier_test.go"
	if err := check.TestInPackage("text/scanner", "TestGoLeanScannerIdentifier", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched scanner identifiers on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
