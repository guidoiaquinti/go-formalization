package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	add := func(verb rune, size int, text string) {
		fmt.Fprintf(&input, "%d %d", verb, size)
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	inputs := []string{"", "?", "  ", "\n1", " \t-1", "+0", "-0x1", "0b101", "0O11", "03_7",
		"0x", "0x_1", "08", "0x!", "127", "128", "255", "256", "-128", "-129",
		"32767", "32768", "65535", "65536", "9223372036854775807", "9223372036854775808",
		"18446744073709551615", "18446744073709551616", "U+00e9", "U-00e9", "u+21",
		"U+", "\x00", "\xff", "界"}
	verbs := []rune("bdoUxXvcq")
	sizes := []int{8, 16, 32, 64}
	for _, text := range inputs {
		for _, verb := range verbs {
			for _, size := range sizes {
				add(verb, size, text)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := inputs[random.IntN(len(inputs))]
			if random.IntN(2) == 0 {
				base := []int{2, 8, 10, 16}[random.IntN(4)]
				text = strconv.FormatUint(random.Uint64(), base)
				if random.IntN(2) == 0 {
					text = "-" + text
				}
			}
			add(verbs[random.IntN(len(verbs))], sizes[random.IntN(len(sizes))], text)
		}
	}
	output := check.LeanRows("godiff-fmt-scan-integer", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scan-integer-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCAN_INTEGER_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scan-integer/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScanInteger", dir+"export_test.go", dir+"integer_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt integer scanning on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
