package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Byte, Mask uint8
	Index      uint64
	Want       string
}

func main() {
	f, err := os.CreateTemp("", "golean-mark-bits-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	encoder := gob.NewEncoder(writer)
	indices := [...]uint64{0, 1, 7, 8, math.MaxUint32, math.MaxUint32 + 1, math.MaxUint64 - 1, math.MaxUint64}
	const batchSize = 8192
	for first := 0; first < 256*256; first += batchSize {
		var input bytes.Buffer
		var rows [batchSize]fixture
		for i := range rows {
			pair := first + i
			b, m := pair/256, pair%256
			r := fixture{Byte: uint8(b), Mask: uint8(m), Index: indices[(b+m)%len(indices)]}
			rows[i] = r
			fmt.Fprintln(&input, r.Byte, r.Mask, r.Index)
		}
		for i, got := range check.LeanRows("godiff-runtime-mark-bits", len(rows), &input) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_MARK_BITS", f.Name()))
	const dir = "difftest/runtime/mark-bits/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanMarkBits", dir+"export_test.go", dir+"bits_test.go"))
	fmt.Println("65536 exhaustive byte/mask fixtures with rotating uint64 index boundaries")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
