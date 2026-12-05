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
	countRows := 0
	add := func(count, limit, flags int, r rune, width, errorTag int, allowed string) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d", count, limit, flags, r, width, errorTag)
		for _, b := range []byte(allowed) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		countRows++
	}
	for count := -1; count <= 2; count++ {
		for limit := -1; limit <= 2; limit++ {
			for flags := range 8 {
				for _, r := range []rune{0, '\n', 'x', '界', '�'} {
					for width := range 5 {
						for tag := range 3 {
							for _, allowed := range []string{"", "\xFFx", "界�\n" + string(r)} {
								add(count, limit, flags, r, width, tag, allowed)
							}
						}
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			count := random.IntN(81) - 40
			r := rune(random.IntN(0x110000))
			if random.IntN(4) == 0 {
				r = '\n'
			}
			allowed := "界\xffx"
			if random.IntN(2) == 0 {
				allowed += string(r)
			}
			add(count, count+random.IntN(9)-4, random.IntN(8), r, random.IntN(5), random.IntN(3), allowed)
		}
	}
	output := check.LeanRows("godiff-fmt-scanner-rune", countRows, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scanner-rune-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCANNER_RUNE_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scanner-rune/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScannerRune", dir+"export_test.go", dir+"rune_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt scanner rune transitions on %d cases\n", countRows)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
