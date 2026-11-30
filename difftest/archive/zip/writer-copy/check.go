package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode int
	Data []byte
	Want string
}

func main() {
	file, err := os.CreateTemp("", "zip-writer-copy-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			openErr, createErr, copyErr := 0, 0, 0
			retained := c.Mode != 3
			active := len(c.Data) != 0
			switch c.Mode {
			case 1, 2:
				openErr = c.Mode
			case 3, 4:
				createErr = c.Mode
			case 5, 6, 7:
				if active {
					copyErr = c.Mode
				}
			}
			fmt.Fprintln(&input, openErr, createErr, copyErr, bit(retained), bit(active))
		}
		for i, result := range check.LeanRows("godiff-zip-writer-copy", len(rows), &input) {
			rows[i].Want = result
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d copy cases\n", label, len(rows))
	}
	var fixed []fixture
	for mode := range 9 {
		for _, data := range [][]byte{nil, []byte{1}, []byte{1, 0, 3}, bytes.Repeat([]byte{0x80, 0xff}, 17000)} {
			fixed = append(fixed, fixture{Mode: mode, Data: data})
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				mode := rng.Intn(8)
				if mode >= 4 {
					mode++
				} // Large header allocation is exercised by the fixed cases.
				data := make([]byte, rng.Intn(100))
				rng.Read(data)
				rows[i] = fixture{Mode: mode, Data: data}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_WRITER_COPY", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanWriterCopy", "difftest/archive/zip/writer-copy/testdata/copy_test.go"))
}

func bit(v bool) int {
	if v {
		return 1
	}
	return 0
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
