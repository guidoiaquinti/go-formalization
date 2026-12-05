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
	add := func(limit int, format, text string) {
		fmt.Fprintf(&input, "%d %d", limit, len(format))
		for _, chunk := range []string{format, text} {
			for _, b := range []byte(chunk) {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		input.WriteByte('\n')
		count++
	}
	formats := []string{"", "%", "%d", "%%", "a%%", "a%d", "界", "a ", " a", "\r\n",
		" \n ", "\n\n", "\u2003x", "a\xff", "a\n%b", "\n \n "}
	inputs := []string{"", "a", "a%", "a99", "ab", "界", "\xff", "a\xff", "a\n",
		"\n", "\r\n", "\n\n", " \t", "\u2003x", " a", "  \n\t x"}
	for _, format := range formats {
		for _, text := range inputs {
			for _, limit := range []int{0, 1, 2, 20} {
				add(limit, format, text)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := inputs[random.IntN(len(inputs))]
			format := formats[random.IntN(len(formats))]
			if random.IntN(2) == 0 {
				text += inputs[random.IntN(len(inputs))]
				format += formats[random.IntN(len(formats))]
			}
			add(random.IntN(20), format, text)
		}
	}
	output := check.LeanRows("godiff-fmt-scan-advance", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scan-advance-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCAN_ADVANCE_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scan-advance/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScanAdvance", dir+"export_test.go", dir+"advance_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt format advance on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
