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
	add := func(limit, retain int, text string) {
		fmt.Fprintf(&input, "%d %d", limit, retain)
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	inputs := []string{"", "0", "0a", "aB", "aB00!", "aB0!", "x0", " 12", "fF\xff",
		"f\xff", "界", "01界", "01\n", "abcdefABCDEF"}
	for _, text := range inputs {
		for _, limit := range []int{0, 1, 2, 3, 5, 20} {
			for retain := range 2 {
				add(limit, retain, text)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := []byte(inputs[random.IntN(len(inputs))])
			for range random.IntN(12) {
				if random.IntN(4) == 0 {
					text = append(text, byte(random.Uint32()))
				} else {
					text = append(text, "0123456789abcdefABCDEF"[random.IntN(22)])
				}
			}
			add(random.IntN(32), random.IntN(2), string(text))
		}
	}
	output := check.LeanRows("godiff-fmt-scan-hex", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scan-hex-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCAN_HEX_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scan-hex/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScanHex", dir+"export_test.go", dir+"hex_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt hexadecimal scanning on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
