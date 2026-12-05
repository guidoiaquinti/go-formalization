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
	add := func(verb rune, text []byte) {
		fmt.Fprint(&input, verb)
		for _, b := range text {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	for _, verb := range []rune{-1 << 31, -1, 0, 'd', '界', '😀', 0x7f, 0x80, 0x7ff,
		0x800, 0xd7ff, 0xd800, 0xdfff, 0xe000, 0xfffd, 0x10000, 0x10ffff, 0x110000, 1<<31 - 1} {
		for _, prefix := range [][]byte{nil, {0}, {0xff, ':'}, []byte("prior😀")} {
			add(verb, prefix)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			verb := rune(random.Uint32())
			if random.IntN(2) == 0 {
				verb = rune(random.IntN(0x110000))
			}
			prefix := make([]byte, random.IntN(31))
			for j := range prefix {
				prefix[j] = byte(random.Uint32())
			}
			add(verb, prefix)
		}
	}
	output := check.LeanRows("godiff-fmt-argument-diagnostics", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-argument-diagnostics-*")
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
	if err := os.Setenv("GOLEAN_FMT_ARGUMENT_DIAGNOSTICS_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/argument-diagnostics/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtArgumentDiagnostics", dir+"export_test.go", dir+"diagnostics_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt argument diagnostics on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
