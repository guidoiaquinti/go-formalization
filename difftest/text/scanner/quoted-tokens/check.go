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
	add := func(mode, delimiter int, data []byte) {
		prefix := fmt.Sprintf("%d %d", mode, delimiter)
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
	for mode := range 5 {
		for _, delimiter := range []int{34, 39} {
			if mode == 4 {
				delimiter -= 34
				if delimiter == 0 {
					delimiter = 42
				} else {
					delimiter = 47
				}
			}
			for _, data := range [][]byte{[]byte(""), []byte("x12!"), []byte("U0010ffff!"), []byte("u00e9!"), []byte("377!"), []byte("x1!"), []byte("q!"), []byte("\n'"), []byte("\\xzz"), []byte("x'\\\n"), []byte("a\n!"), []byte("é`!"), []byte("*/!"), []byte("a**/!"), {97, 255, 0, 39, 33}} {
				add(mode, delimiter, data)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		alphabet := []byte("0012389_abcdefABCDEFxXuUnrq* /\n\r'\"`\\")
		for range 20000 {
			data := make([]byte, random.IntN(24))
			for j := range data {
				if random.IntN(9) == 0 {
					data[j] = byte(random.Uint32())
				} else {
					data[j] = alphabet[random.IntN(len(alphabet))]
				}
			}
			quote := []int{34, 39}[random.IntN(2)]
			for mode := range 4 {
				add(mode, quote, data)
			}
			add(4, []int{42, 47}[random.IntN(2)], data)
		}
	}
	output := check.LeanRows("godiff-scanner-quoted-tokens", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-scanner-quoted-tokens-*")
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
	if err := os.Setenv("GOLEAN_SCANNER_QUOTED_TOKENS_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/text/scanner/quoted-tokens/testdata/quoted_tokens_test.go"
	if err := check.TestInPackage("text/scanner", "TestGoLeanScannerQuotedTokens", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched scanner literal and comment helpers on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
