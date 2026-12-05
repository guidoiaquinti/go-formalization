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
	add := func(limit, flags int, text string) {
		fmt.Fprintf(&input, "%d %d", limit, flags)
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	spaces := []string{"", "\r", "\n", "\r\n", " \t", "\u2003", "\r ", "\u0085", "\r\n\r"}
	for flags := range 8 {
		for _, limit := range []int{0, 1, 2, 3, 10} {
			for _, space := range spaces {
				for _, tail := range []string{"", "x", "界", "\xff", "\x00", "%", "%%", "%x"} {
					add(limit, flags, space+tail)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var text []byte
			for range random.IntN(10) {
				if random.IntN(5) == 0 {
					text = append(text, byte(random.Uint32()))
				} else {
					text = append(text, spaces[random.IntN(len(spaces))]...)
				}
			}
			if random.IntN(2) == 0 {
				text = append(text, '%')
			}
			add(random.IntN(24), random.IntN(8), string(text))
		}
	}
	output := check.LeanRows("godiff-fmt-skip-space", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-skip-space-*")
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
	if err := os.Setenv("GOLEAN_FMT_SKIP_SPACE_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/skip-space/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtSkipSpace", dir+"export_test.go", dir+"space_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt whitespace and percent scanning on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
