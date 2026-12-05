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
	add := func(kind int, verb rune, text string) {
		fmt.Fprintf(&input, "%d %d", kind, verb)
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	inputs := []string{"", " ", "127", "128", "255", "256", "-1", "0x1f", "0x", "0xff", "true",
		"fals?", "?", "é 界", "00FF", "\"界\\n\"", "`raw`!", "\xff"}
	verbs := []rune("vdcsqxXtz界")
	for kind := range 15 {
		for _, text := range inputs {
			for _, verb := range verbs {
				add(kind, verb, text)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := inputs[random.IntN(len(inputs))]
			if random.IntN(2) == 0 {
				text += inputs[random.IntN(len(inputs))]
			}
			add(random.IntN(15), verbs[random.IntN(len(verbs))], text)
		}
	}
	output := check.LeanRows("godiff-fmt-scan-one", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-scan-one-*")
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
	if err := os.Setenv("GOLEAN_FMT_SCAN_ONE_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/scan-one/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtScanOne", dir+"export_test.go", dir+"one_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt single-operand scanning on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
