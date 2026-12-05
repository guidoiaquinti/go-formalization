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
	add := func(limit, have int, text, allowed, token string) {
		fmt.Fprintf(&input, "%d %d %d %d", limit, have, len(text), len(allowed))
		for _, chunk := range []string{text, allowed, token} {
			for _, b := range []byte(chunk) {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		input.WriteByte('\n')
		count++
	}
	inputs := []string{"", "1", "12x", "x1", "10_1", "界1", "\xff1", "\xe2\x82"}
	alphabet := []string{"", "01", "0123456789_", "0123456789aAbBcCdDeEfF", "界�01"}
	for _, text := range inputs {
		for _, allowed := range alphabet {
			for _, limit := range []int{0, 1, 2, 20} {
				for have := range 2 {
					for _, token := range []string{"", "-0x"} {
						add(limit, have, text, allowed, token)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var text []byte
			for range random.IntN(10) {
				if random.IntN(4) == 0 {
					text = append(text, byte(random.Uint32()))
				} else {
					text = append(text, inputs[random.IntN(len(inputs))]...)
				}
			}
			add(random.IntN(25), random.IntN(2), string(text),
				alphabet[random.IntN(len(alphabet))], inputs[random.IntN(len(inputs))])
		}
	}
	output := check.LeanRows("godiff-fmt-scan-number", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scan-number-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCAN_NUMBER_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scan-number/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScanNumber", dir+"export_test.go", dir+"number_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt number scanning on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
