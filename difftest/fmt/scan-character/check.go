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
	add := func(width, limit int, text string) {
		fmt.Fprintf(&input, "%d %d", width, limit)
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	widths := []int{8, 16, 32, 64}
	for _, width := range widths {
		for _, limit := range []int{0, 1, 2} {
			for _, text := range []string{"", "\x00", "\x7f", "\u0080", "\u7fff", "\u8000",
				"\uFFFD", "\xff", "\xe2\x82", "\U0010ffff", "界x", "\n"} {
				add(width, limit, text)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := []byte(string(rune(random.IntN(0x110000))))
			if random.IntN(3) == 0 {
				text = []byte{byte(random.Uint32())}
			}
			for range random.IntN(4) {
				text = append(text, byte(random.Uint32()))
			}
			add(widths[random.IntN(len(widths))], random.IntN(3), string(text))
		}
	}
	output := check.LeanRows("godiff-fmt-scan-character", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scan-character-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCAN_CHARACTER_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scan-character/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScanCharacter", dir+"export_test.go", dir+"character_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt character scanning on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
