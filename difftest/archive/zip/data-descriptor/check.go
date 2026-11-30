package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const signature = 0x08074b50

type fixture struct {
	Mode, Error, Count                 int
	Enabled                            bool
	CRC, Compressed, Uncompressed      uint32
	LargeCompressed, LargeUncompressed uint64
	Data                               []byte
	Want                               string
}

func boundaries() []fixture {
	var rows []fixture
	for _, first := range []uint32{0, 1, signature} {
		for length := range 25 {
			for _, chunk := range []int{1, 4, 16} {
				for errCode := 1; errCode <= 3; errCode++ {
					for _, crc := range []uint32{0, 1, signature, math.MaxUint32} {
						d := make([]byte, 24)
						binary.LittleEndian.PutUint32(d, first)
						rows = append(rows, fixture{Error: errCode, Count: chunk, CRC: crc, Data: d[:length]})
					}
				}
			}
		}
	}
	for _, enabled := range []bool{false, true} {
		for errCode := range 4 {
			for _, count := range []int{0, 1, 16, 24} {
				for _, size := range []uint64{0, math.MaxUint32, 1 << 32, math.MaxUint64} {
					rows = append(rows,
						fixture{Mode: 1, Error: errCode, Count: count, Enabled: enabled, CRC: 0x89abcdef,
							Compressed: 17, Uncompressed: 229, LargeCompressed: size, LargeUncompressed: 5},
						fixture{Mode: 1, Error: errCode, Count: count, Enabled: enabled, CRC: 0x89abcdef,
							Compressed: 17, Uncompressed: 229, LargeCompressed: 5, LargeUncompressed: size})
				}
			}
		}
	}
	return rows
}

func sample(rng *rand.Rand, index int) fixture {
	if index%2 == 0 {
		data := make([]byte, 32)
		rng.Read(data)
		signed := rng.Intn(2) == 0
		crc := rng.Uint32()
		if signed {
			binary.LittleEndian.PutUint32(data, signature)
		}
		if rng.Intn(2) == 0 {
			if signed {
				binary.LittleEndian.PutUint32(data[4:], crc)
			} else {
				binary.LittleEndian.PutUint32(data, crc)
			}
		}
		return fixture{Error: 1 + rng.Intn(3), Count: 1 + rng.Intn(20), CRC: crc,
			Data: data[:rng.Intn(33)]}
	}
	compressed, uncompressed := uint64(rng.Uint32()), uint64(rng.Uint32())
	if rng.Intn(2) == 0 {
		compressed = rng.Uint64()
	}
	if rng.Intn(2) == 0 {
		uncompressed = rng.Uint64()
	}
	return fixture{Mode: 1, Error: rng.Intn(4), Count: rng.Intn(25), Enabled: rng.Intn(2) != 0,
		CRC: rng.Uint32(), Compressed: rng.Uint32(), Uncompressed: rng.Uint32(),
		LargeCompressed: compressed, LargeUncompressed: uncompressed}
}

func main() {
	f, err := os.CreateTemp("", "golean-zip-data-descriptor-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			if c.Mode == 0 {
				fmt.Fprint(&input, c.Mode, " ", c.Error, " ", c.CRC)
				for _, value := range c.Data {
					fmt.Fprint(&input, " ", value)
				}
				fmt.Fprintln(&input)
			} else {
				enabled := 0
				if c.Enabled {
					enabled = 1
				}
				fmt.Fprintln(&input, c.Mode, enabled, c.CRC, c.Compressed, c.Uncompressed,
					c.LargeCompressed, c.LargeUncompressed, c.Error)
			}
		}
		for i, got := range check.LeanRows("godiff-zip-data-descriptor", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = sample(rng, i)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_DATA_DESCRIPTOR", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanDataDescriptor",
		"difftest/archive/zip/data-descriptor/testdata/descriptor_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
