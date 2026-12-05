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
	inputs := []string{"", "?", "`", "``", "`a\r\n\xff`!", "\"", "\"\"", "\"界\\n\"x",
		"\"\\xFF\"", "\"\\q\"", "\"a\n\"", "\"\\\"x\"", "\"\\", "\"\xff\""}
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
			const alphabet = "\"\\`xna012"
			for range random.IntN(10) {
				if random.IntN(3) == 0 {
					text = append(text, byte(random.Uint32()))
				} else {
					text = append(text, alphabet[random.IntN(len(alphabet))])
				}
			}
			add(random.IntN(32), random.IntN(2), string(text))
		}
	}
	output := check.LeanRows("godiff-fmt-quoted-string", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-quoted-string-*")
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
	if err := os.Setenv("GOLEAN_FMT_QUOTED_STRING_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/quoted-string/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtQuotedString", dir+"export_test.go", dir+"quote_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt quoted-string scanning on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
