package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	add := func(r rune, data string) {
		fmt.Fprint(&input, r)
		for _, b := range []byte(data) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	for r := rune(0); r < 65536; r++ {
		add(r, string(r))
		add(r-65536, "")
	}
	corpus := []string{"", "éXa", "界x😀", "\x80x", "é\xff\uFFFD", "x", "X", "a", "\x00"}
	for _, data := range corpus {
		for _, r := range []rune{-1 << 31, -1, 0, 'a', 'x', 'X', 'é', '界', '😀',
			0xfffd, 65536, 0x10ffff, 0x110000, 1<<31 - 1} {
			add(r, data)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var data []byte
			for range random.IntN(9) {
				if random.IntN(3) == 0 {
					data = append(data, byte(random.Uint32()))
				} else {
					data = append(data, corpus[random.IntN(len(corpus))]...)
				}
			}
			r := rune(random.Uint32())
			if len(data) > 0 && random.IntN(2) == 0 {
				r, _ = utf8.DecodeRune(data[random.IntN(len(data)):])
			}
			add(r, string(data))
		}
	}
	output := check.LeanRows("godiff-fmt-scanner-classes", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scanner-classes-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCANNER_CLASSES_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scanner-classes/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScannerClasses", dir+"export_test.go", dir+"classes_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt scanner classifications on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
