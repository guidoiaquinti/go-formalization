package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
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
	Position, Size uint64
	Sticky, Err    int
	CRC            uint32
	Prefix, Data   []byte
	HasDescriptor  bool
	Descriptor     []byte
	Want           string
}

func descriptor(sign bool, crc uint32) []byte {
	buf := make([]byte, 12)
	if sign {
		buf = make([]byte, 16)
		binary.LittleEndian.PutUint32(buf, 0x08074b50)
		binary.LittleEndian.PutUint32(buf[4:], crc)
	} else {
		binary.LittleEndian.PutUint32(buf, crc)
	}
	return buf
}

func boundaries() []fixture {
	var rows []fixture
	body := []byte{0xff, 0}
	crc := crc32.ChecksumIEEE(body)
	for _, pos := range []uint64{0, 4, math.MaxUint64} {
		for _, size := range []uint64{0, 1, 2, 4, 6, 8, math.MaxUint64} {
			for backend := range 4 {
				for _, sticky := range []int{0, 1, 2, 3, 4, 5} {
					for _, expected := range []uint32{0, crc, crc ^ 1} {
						for _, desc := range [][]byte{nil, {}, descriptor(false, expected), descriptor(true, expected), descriptor(false, expected^1), {1, 2, 3, 4}} {
							rows = append(rows, fixture{Position: pos, Size: size, Sticky: sticky,
								Err: backend, CRC: expected, Data: body, HasDescriptor: desc != nil, Descriptor: desc})
						}
					}
				}
			}
		}
	}
	return rows
}

func main() {
	f, err := os.CreateTemp("", "golean-zip-checksum-read-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			start := crc32.ChecksumIEEE(c.Prefix)
			first := crc32.Update(start, crc32.IEEETable, c.Data)
			second := crc32.Update(first, crc32.IEEETable, c.Data)
			desc := 0
			if c.HasDescriptor {
				desc = 1
			}
			fmt.Fprint(&input, c.Position, " ", c.Size, " ", c.Sticky, " ", len(c.Data),
				" ", c.Err, " ", c.CRC, " ", first, " ", second, " ", desc)
			for _, value := range c.Descriptor {
				fmt.Fprint(&input, " ", value)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-zip-checksum-read", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		randomBytes := func(maxSize int) []byte {
			data := make([]byte, rng.Intn(maxSize))
			rng.Read(data)
			return data
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				c := fixture{Position: uint64(rng.Intn(65)), Err: rng.Intn(4),
					Prefix: randomBytes(10), Data: randomBytes(33), HasDescriptor: rng.Intn(2) == 0}
				n := c.Position + uint64(len(c.Data))
				c.Size = n + uint64(rng.Intn(3)-1)
				if i%7 == 0 {
					c.Sticky = rng.Intn(6)
				}
				c.CRC = crc32.Update(crc32.ChecksumIEEE(c.Prefix), crc32.IEEETable, c.Data)
				if rng.Intn(3) == 0 {
					c.CRC = rng.Uint32()
				}
				if c.HasDescriptor {
					c.Descriptor = descriptor(i%2 == 0, c.CRC)
					if i%3 == 0 {
						c.Descriptor = c.Descriptor[:rng.Intn(len(c.Descriptor)+1)]
					}
				}
				rows[i] = c
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_CHECKSUM_READ", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanChecksumRead", "difftest/archive/zip/checksum-read/testdata/checksum_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
