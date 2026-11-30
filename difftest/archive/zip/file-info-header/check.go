package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Name          string
	Size, Seconds int64
	Nanos, Offset int
	Mode          uint32
	Want          string
}

func boundaries() []fixture {
	var rows []fixture
	for _, name := range []string{"", "plain", "some/dir/", "nul\x00\xff"} {
		for _, size := range []int64{math.MinInt64, -1, 0, 1, math.MaxUint32 - 1, math.MaxUint32, math.MaxUint32 + 1, math.MaxInt64} {
			for _, mode := range []uint32{0, 0o200, 0o755, 0x800001ed, 0x080001ff, 0xffffffff} {
				for _, ts := range []int64{-62135596800, -1, 315532799, 315532800, 4354819199, 4354819200} {
					rows = append(rows, fixture{Name: name, Size: size, Mode: mode, Seconds: ts, Nanos: 999999999, Offset: 19800})
				}
			}
		}
	}
	return rows
}

func main() {
	file, err := os.CreateTemp("", "golean-zip-file-info-header-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			instant := time.Unix(c.Seconds, int64(c.Nanos)).UTC()
			year, month, day := instant.Date()
			hour, minute, second := instant.Clock()
			fmt.Fprint(&input, c.Size, " ", c.Seconds, " ", c.Nanos, " ", year, " ", int(month), " ", day, " ", hour, " ", minute, " ", second, " ", c.Mode)
			for _, b := range []byte(c.Name) {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, result := range check.LeanRows("godiff-zip-file-info-header", len(rows), &input) {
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
				name := make([]byte, rng.Intn(25))
				rng.Read(name)
				size := int64(rng.Uint64())
				if i%2 == 0 {
					size = int64(rng.Uint32())
				}
				rows[i] = fixture{Name: string(name), Size: size, Seconds: rng.Int63n(120000000000) - 60000000000,
					Nanos: rng.Intn(1000000000), Offset: rng.Intn(86401) - 43200, Mode: rng.Uint32()}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_FILE_INFO_HEADER", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanFileInfoHeader", "difftest/archive/zip/file-info-header/testdata/file_info_header_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
