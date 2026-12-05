package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	add := func(offset, srcPos, width, line, column, lastLineLen int64, filename []byte) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d", offset, srcPos, width, line, column, lastLineLen)
		for _, b := range filename {
			fmt.Fprintf(&input, " %d", b)
		}
		input.WriteByte('\n')
		count++
	}
	for _, column := range []int64{-1, 0, 1, 20} {
		for _, lastLineLen := range []int64{-1, 0, 1, 25} {
			add(0, 0, 0, 0, column, lastLineLen, nil)
			add(1024, 17, 4, 3, column, lastLineLen, []byte("文"))
			add(math.MaxInt64, 1, 2, math.MinInt64, column, lastLineLen, []byte{0xff, 0})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			filename := make([]byte, random.IntN(18))
			for i := range filename {
				filename[i] = byte(random.Uint32())
			}
			add(int64(random.Uint64()), int64(random.IntN(1025)), int64(random.IntN(5)),
				int64(random.Uint64()), int64(random.IntN(4)-1), int64(random.IntN(4)-1), filename)
		}
	}
	rows := bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n"))
	output := check.LeanRows("godiff-scanner-pos", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-scanner-pos-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range rows {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_SCANNER_POS_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/text/scanner/pos/testdata/pos_test.go"
	if err := check.TestInPackage("text/scanner", "TestGoLeanScannerPos", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched Scanner.Pos on %d states\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
