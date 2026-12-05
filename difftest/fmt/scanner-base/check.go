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
	add := func(verb rune, text, allowed string) {
		fmt.Fprintf(&input, "%d %d", verb, len(text))
		for _, chunk := range []string{text, allowed} {
			for _, b := range []byte(chunk) {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		input.WriteByte('\n')
		count++
	}
	verbs := []rune("bdoUxXvOss界�")
	prefixes := []string{"", "0", "00", "0b", "0B", "0o", "0O", "0x", "0X", "0界", "界", "0\xff", "\x00"}
	for _, verb := range verbs {
		for _, prefix := range prefixes {
			for _, allowed := range []string{"", "bdoUxXv", "\xff界", string(verb)} {
				add(verb, prefix, allowed)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := []byte(prefixes[random.IntN(len(prefixes))])
			for range random.IntN(10) {
				text = append(text, byte(random.Uint32()))
			}
			verb := rune(random.Uint32())
			if random.IntN(2) == 0 {
				verb = verbs[random.IntN(len(verbs))]
			}
			allowed := "v\xff界"
			if random.IntN(2) == 0 {
				allowed += string(verb)
			}
			add(verb, string(text), allowed)
		}
	}
	output := check.LeanRows("godiff-fmt-scanner-base", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scanner-base-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCANNER_BASE_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scanner-base/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScannerBase", dir+"export_test.go", dir+"base_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt scanner bases and verbs on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
