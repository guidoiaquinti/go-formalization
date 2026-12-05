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
	add := func(value, width, prec int, verb rune, flags, mode int) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", value, width, prec, verb, flags, mode)
		count++
	}
	verbs := []rune("tvTdxs界😀")
	for flags := range 128 {
		for _, verb := range verbs {
			for _, dimensions := range [][2]int{{0, 0}, {4, 1}, {5, 2}, {6, 8}} {
				for value := range 2 {
					for mode := range 3 {
						add(value, dimensions[0], dimensions[1], verb, flags, mode)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(random.IntN(2), random.IntN(100), random.IntN(80),
				verbs[random.IntN(len(verbs))], random.IntN(128), random.IntN(3))
		}
	}
	output := check.LeanRows("godiff-fmt-bool-dispatch", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-bool-dispatch-*")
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
	if err := os.Setenv("GOLEAN_FMT_BOOL_DISPATCH_CASES", file.Name()); err != nil {
		return err
	}
	const dir = "difftest/fmt/bool-dispatch/testdata/"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtBoolDispatch", dir+"export_test.go", dir+"dispatch_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt boolean dispatch on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
