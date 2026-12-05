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
	add := func(seed, srcPos, srcEnd, srcOffset, line, col, lastLine, lastChar,
		tokPos, tokEnd, ch, err, errorCount int, mode, white uint64, ident, pOffset, pLine, pCol, source int) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d\n",
			seed, srcPos, srcEnd, srcOffset, line, col, lastLine, lastChar, tokPos, tokEnd, ch, err, errorCount, mode, white,
			ident, pOffset, pLine, pCol, source)
		count++
	}
	for source := range 3 {
		for err := range 2 {
			for ident := range 2 {
				add(255, 17, 19, 23, 11, 7, 8, 4, 9, 10, -1, err, 5, ^uint64(0), ^uint64(0), ident, 29, 30, 31, source)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			signed := func() int { return int(int64(random.Uint64())) }
			add(random.IntN(256), random.IntN(1025), random.IntN(1025), signed(), signed(), signed(), signed(),
				random.IntN(5), signed(), signed(), int(int32(random.Uint32())), random.IntN(2), signed(),
				random.Uint64(), random.Uint64(), random.IntN(2), signed(), signed(), signed(), random.IntN(3))
		}
	}
	output := check.LeanRows("godiff-scanner-init", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-scanner-init-*")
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
	if err := os.Setenv("GOLEAN_SCANNER_INIT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/text/scanner/init/testdata/init_test.go"
	if err := check.TestInPackage("text/scanner", "TestGoLeanScannerInit", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched Scanner.Init on %d states\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
