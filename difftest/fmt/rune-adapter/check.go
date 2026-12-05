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
	add := func(ops, ending int, data []byte) {
		fmt.Fprintf(&input, "%d %d", ops, ending)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	for ops := range 6561 {
		for _, data := range [][]byte{nil, []byte("a界😀"), {0xe2, 0x82}, {0xe2, 'x'},
			{0xf0, 0x90, 0x80, 'x'}, {0xff, 0x80}, []byte("�")} {
			for ending := 1; ending <= 2; ending++ {
				add(ops, ending, data)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := make([]byte, random.IntN(21))
			for j := range data {
				data[j] = byte(random.Uint32())
			}
			add(random.IntN(6561), 1+random.IntN(2), data)
		}
	}
	output := check.LeanRows("godiff-fmt-rune-adapter", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-rune-adapter-*")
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
	if err := os.Setenv("GOLEAN_FMT_RUNE_ADAPTER_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/rune-adapter/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtRuneAdapter", dir+"export_test.go", dir+"adapter_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt rune adapter on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
