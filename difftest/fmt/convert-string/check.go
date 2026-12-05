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
	add := func(verb rune, limit int, text string) {
		fmt.Fprintf(&input, "%d %d", verb, limit)
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	inputs := []string{"", " ", "\n1", "abc", "012x", "00FF", "0g", "  \xff", "界 tail",
		"`a\r\n`!", "\"界\\n\"x", "\"\\xFF\"", "\"\\q\"", "\"\\", "\"\xff\""}
	verbs := []rune("svqxXdz界")
	for _, text := range inputs {
		for _, limit := range []int{0, 1, 2, 3, 5, 30} {
			for _, verb := range verbs {
				add(verb, limit, text)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := []byte(inputs[random.IntN(len(inputs))])
			for range random.IntN(10) {
				text = append(text, byte(random.Uint32()))
			}
			add(verbs[random.IntN(len(verbs))], random.IntN(31), string(text))
		}
	}
	output := check.LeanRows("godiff-fmt-convert-string", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-convert-string-*")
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
	if err := os.Setenv("GOLEAN_FMT_CONVERT_STRING_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/convert-string/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtConvertString", dir+"export_test.go", dir+"string_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt string conversion on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
