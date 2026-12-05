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
	rows := 0
	add := func(count, mode int, format, text string) {
		fmt.Fprintf(&input, "%d %d %d", count, len(format), mode)
		for _, chunk := range []string{format, text} {
			for _, b := range []byte(chunk) {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		input.WriteByte('\n')
		rows++
	}
	formats := []string{"", "%", "%s", "%v", "%q", "%x", "%X", "%d",
		"%1s%2s", "%2q", "%2x", "%0v", "a%%", "%2%", "%s %s", "%s\n%s", "a%s", "界%s"}
	inputs := []string{"", "a", "a%", "a99", "ab cd", "界", "\xff", "a\xff", "a\n",
		"\n", "\r\n", " \t", "\u2003x", " a", "\"é\"", "`raw`!"}
	for _, format := range formats {
		for _, text := range inputs {
			for count := range 3 {
				for mode := range 2 {
					add(count, mode, format, text)
				}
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
			add(random.IntN(4), random.IntN(2), format, text)
		}
	}
	output := check.LeanRows("godiff-fmt-do-scanf", rows, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-do-scanf-*")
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
	if err := os.Setenv("GOLEAN_FMT_DO_SCANF_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/do-scanf/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtDoScanf", dir+"export_test.go", dir+"scanf_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt formatted scanning on %d cases\n", rows)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
