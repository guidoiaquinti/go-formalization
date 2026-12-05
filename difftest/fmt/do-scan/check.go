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
	add := func(text string, targets []int) {
		fmt.Fprint(&input, len(text))
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
		}
		for _, kind := range targets {
			fmt.Fprintf(&input, " %d", kind)
		}
		input.WriteByte('\n')
		count++
	}
	inputs := []string{"", "\r\n", " \t", "abc", "abc\nxyz", "abc\r\nxyz",
		"é 界", "abc xyz   ", "a\u2003b", "a\x80 b", "a b c", "abc\n"}
	targets := [][]int{nil, {0}, {1}, {0, 1}, {1, 0, 1}, {2}, {0, 3}, {1, 2, 0}}
	for _, text := range inputs {
		for _, dst := range targets {
			add(text, dst)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := inputs[random.IntN(len(inputs))]
			if random.IntN(2) == 0 {
				text += inputs[random.IntN(len(inputs))]
			}
			add(text, targets[random.IntN(len(targets))])
		}
	}
	output := check.LeanRows("godiff-fmt-do-scan", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-do-scan-*")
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
	if err := os.Setenv("GOLEAN_FMT_DO_SCAN_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/do-scan/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtDoScan", dir+"export_test.go", dir+"scan_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt default scanning on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
