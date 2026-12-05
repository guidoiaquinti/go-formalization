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
	add := func(format string, args []int) {
		fmt.Fprint(&input, len(format))
		for _, b := range []byte(format) {
			fmt.Fprintf(&input, " %d", b)
		}
		for _, arg := range args {
			fmt.Fprintf(&input, " %d", arg)
		}
		input.WriteByte('\n')
		count++
	}
	formats := []string{"", "literal界", "%%", "%", "%d", "%#v", "%#08x", "%+-8d",
		"%s", "%q", "%T", "%物", "%[2]d", "%[0]d", "%[2]6d", "%[2].2d", "%*d",
		"%.*d", "%[2]*.[1]*[3]d", "%[3]w", "%w", "%[x]v", "%.s", "%.*s", "%*[2]d",
		"%[2]d/%d", "%z", "%5%", "%[2]", "%5.s", "%04U"}
	inputArgs := [][]int{nil, {0}, {-7, 3}, {100, 4, -2}, {7, 100, 2}, {1, 2, 3, 4}}
	for _, format := range formats {
		for _, args := range inputArgs {
			add(format, args)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			text := formats[random.IntN(len(formats))]
			if random.IntN(2) == 0 {
				text += "/" + formats[random.IntN(len(formats))]
			}
			add(text, inputArgs[random.IntN(len(inputArgs))])
		}
	}
	output := check.LeanRows("godiff-fmt-do-printf", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-do-printf-*")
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
	if err := os.Setenv("GOLEAN_FMT_DO_PRINTF_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/do-printf/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtDoPrintf", dir+"export_test.go", dir+"printf_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt printf formatting on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
