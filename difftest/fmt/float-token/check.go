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
	add := func(limit, eof int, text string) {
		fmt.Fprintf(&input, "%d %d", limit, eof)
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	inputs := []string{"", "?", "NaN!", "na?", "n", "+NaN", "Inf", "-iNf!",
		"i?", "1.25e-2x", "0x1.fp+2", "0X_1.FP-1 ", ".3P4", "1e+", "1p2",
		"0x", "0xg", "0x1eP2", "0_1", "12\xff", "界", "1+2i", "(1-2i)", "(1+2i", "0x1p2+0x2p1i",
		"NaN+Infi", "+i", "1++2i", "1+2I", "1 +2i", "(-1.5e2+2p3i)!"}
	for _, text := range inputs {
		for _, limit := range []int{0, 1, 2, 3, 5, 20} {
			for eof := range 2 {
				add(limit, eof, text)
			}
		}
	}
	const alphabet = "NnaAiIfF_0123456789.bBeExXpP+-?"
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := []byte(inputs[random.IntN(len(inputs))])
			for range random.IntN(10) {
				if random.IntN(4) == 0 {
					text = append(text, byte(random.Uint32()))
				} else {
					text = append(text, alphabet[random.IntN(len(alphabet))])
				}
			}
			add(random.IntN(32), random.IntN(2), string(text))
		}
	}
	output := check.LeanRows("godiff-fmt-float-token", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-float-token-*")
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
	if err := os.Setenv("GOLEAN_FMT_FLOAT_TOKEN_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/float-token/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtFloatToken", dir+"export_test.go", dir+"token_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt floating-point and complex tokens on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
