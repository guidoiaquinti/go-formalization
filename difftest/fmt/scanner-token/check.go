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
	add := func(limit, flags, mode int, text string) {
		fmt.Fprintf(&input, "%d %d %d", limit, flags, mode)
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	inputs := []string{"", "\r\n", " \t", "\u2003x", "x1", "12界", "界12", "\xff1",
		"1\x80", "\nA", "A\n", "AB C", "\x00", "\uFFFDx"}
	for flags := range 16 {
		for _, limit := range []int{0, 1, 2, 5} {
			for mode := range 4 {
				for _, text := range inputs {
					add(limit, flags, mode, text)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var text []byte
			for range random.IntN(10) {
				if random.IntN(5) == 0 {
					text = append(text, byte(random.Uint32()))
				} else {
					text = append(text, inputs[random.IntN(len(inputs))]...)
				}
			}
			add(random.IntN(24), random.IntN(16), random.IntN(4), string(text))
		}
	}
	output := check.LeanRows("godiff-fmt-scanner-token", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scanner-token-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCANNER_TOKEN_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scanner-token/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScannerToken", dir+"export_test.go", dir+"token_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt scanner tokens on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
