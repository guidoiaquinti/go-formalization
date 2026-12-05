package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	var inputs []string
	add := func(start, stop, arg, i, argCount, flags, kind int, number int64, data []byte) {
		prefix := fmt.Sprintf("%d %d %d %d %d %d %d %d", start, stop, arg, i, argCount, flags, kind, number)
		fmt.Fprint(&input, prefix)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		inputs = append(inputs, prefix+" "+hex.EncodeToString(data))
		count++
	}
	for _, number := range []int64{-1 << 63, -1000001, -1000000, -1, 0, 1, 1000000, 1000001, 1<<63 - 1} {
		for _, data := range [][]byte{nil, []byte("[0]"), []byte("[1]"), []byte("[10000000]"),
			[]byte("[10000000x]"), []byte("[100000001]"), []byte("[001]"), []byte("x[2]"), []byte("[1x]"), {91, 255, 93}} {
			for kind := range 4 {
				add(0, len(data), 0, 0, 2, 2, kind, number, data)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		alphabet := []byte("0012389[]x.+-")
		for range 20000 {
			var data []byte
			if random.IntN(2) == 0 {
				data = []byte(fmt.Sprintf("[%d]", random.IntN(10000020)))
			} else {
				data = make([]byte, random.IntN(21))
				for j := range data {
					data[j] = alphabet[random.IntN(len(alphabet))]
				}
			}
			number := int64(random.Uint64())
			if random.IntN(2) == 0 {
				number = int64(random.IntN(2000020) - 1000010)
			}
			add(random.IntN(len(data)+1), random.IntN(len(data)+1), random.IntN(3), random.IntN(len(data)+1),
				random.IntN(6), random.IntN(4), random.IntN(6), number, data)
		}
	}
	output := check.LeanRows("godiff-fmt-argument-parsing", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-argument-parsing-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range inputs {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FMT_ARGUMENT_PARSING_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/argument-parsing/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtArgumentParsing", dir+"export_test.go", dir+"argument_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt argument parsing on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
