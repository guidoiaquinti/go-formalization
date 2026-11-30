package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"hash/crc32"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode                 int
	Written              int
	RawCount, Compressed int64
	Prefix, Data         []byte
	Want                 string
}

func boundaries() []fixture {
	var rows []fixture
	counts := []int64{math.MinInt64, -1, 0, 1, math.MaxUint32 - 1, math.MaxUint32, math.MaxUint32 + 1, math.MaxInt64}
	for mode := range 64 {
		for _, raw := range counts {
			for _, compressed := range counts {
				c := fixture{Mode: mode, RawCount: raw, Compressed: compressed}
				if (raw^compressed)&1 != 0 {
					c.Prefix = []byte{0xff, 0x00}
					c.Data = []byte{0x00, 0xff}
					c.Written = len(c.Data)
					if mode&8 != 0 {
						c.Written--
					}
				}
				rows = append(rows, c)
			}
		}
	}
	return rows
}

func main() {
	f, err := os.CreateTemp("", "golean-zip-file-writer-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, c.Mode&1, " ", c.Mode&2, " ", c.Mode&4, " ", c.Written, " ", c.Mode&8, " ", c.Mode&16, " ", c.Mode&32, " ", c.RawCount, " ", c.Compressed, " ", crc32.ChecksumIEEE(c.Prefix))
			for _, b := range c.Data {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, result := range check.LeanRows("godiff-zip-file-writer", len(rows), &input) {
			rows[i].Want = result
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				c := fixture{Mode: rng.Intn(64), RawCount: int64(rng.Uint64()), Compressed: int64(rng.Uint64()), Prefix: make([]byte, rng.Intn(17)), Data: make([]byte, rng.Intn(33))}
				if i%2 == 0 {
					c.RawCount = int64(rng.Uint32())
					c.Compressed = int64(rng.Uint32())
				}
				rng.Read(c.Prefix)
				rng.Read(c.Data)
				c.Written = len(c.Data)
				if c.Mode&8 != 0 {
					c.Written = rng.Intn(len(c.Data) + 1)
				}
				rows[i] = c
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_FILE_WRITER", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanFileWriter", "difftest/archive/zip/file-writer/testdata/file_writer_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
