package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	var inputs []string
	add := func(width, prec, flags int, data []byte) {
		prefix := fmt.Sprintf("%d %d %d", width, prec, flags)
		fmt.Fprint(&input, prefix)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		inputs = append(inputs, prefix+" "+hex.EncodeToString(data))
		count++
	}
	corpus := []string{"", "界😀", "a`", "é\n", "é\t", "é\ufeff",
		"é\x7f", "é\xff", "\x00", "\xe2\x82", "\uFFFD", "\u2028", "\"\\", "\x80"}
	for flags := range 64 {
		for _, width := range []int{0, 1, 2, 5, 14} {
			for _, prec := range []int{0, 1, 2, 5} {
				for _, data := range corpus {
					add(width, prec, flags, []byte(data))
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var data []byte
			for range random.IntN(10) {
				if random.IntN(4) == 0 {
					data = append(data, byte(random.Uint32()))
				} else {
					data = append(data, corpus[random.IntN(len(corpus))]...)
				}
			}
			add(random.IntN(100), random.IntN(24), random.IntN(64), data)
		}
	}
	output := check.LeanRows("godiff-fmt-text-quote", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-text-quote-*")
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
	if err := os.Setenv("GOLEAN_FMT_TEXT_QUOTE_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/text-quote/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtTextQuote", dir+"export_test.go", dir+"quote_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt quoted text on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
