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

type fixture struct {
	Mode, Err, Present, Count int
	Offset                    int64
	Data                      []byte
	Want                      string
}

func putSignature(data []byte, at int, comment uint16) {
	binary.LittleEndian.PutUint32(data[at:], 0x06054b50)
	binary.LittleEndian.PutUint16(data[at+20:], comment)
}

func boundaries() []fixture {
	rows := []fixture{{}, {Data: make([]byte, 21)}, {Data: make([]byte, 22)}}
	for _, comment := range []uint16{0, 1, 22, 65535} {
		for _, tail := range []int{0, 1, 22, int(comment)} {
			data := make([]byte, 44+tail)
			putSignature(data, 0, 0)
			putSignature(data, 22, comment)
			rows = append(rows, fixture{Data: data})
		}
	}
	for _, offset := range []int64{math.MinInt64, math.MinInt64 + 19, math.MinInt64 + 20, -1, 0, 19, 20, 21, math.MaxInt64} {
		for code := range 4 {
			for _, disk := range []uint32{0, 1, math.MaxUint32} {
				for _, disks := range []uint32{0, 1, 2} {
					for _, dest := range []uint64{0, math.MaxInt64, 1 << 63, math.MaxUint64} {
						data := make([]byte, 20)
						binary.LittleEndian.PutUint32(data, 0x07064b50)
						binary.LittleEndian.PutUint32(data[4:], disk)
						binary.LittleEndian.PutUint64(data[8:], dest)
						binary.LittleEndian.PutUint32(data[16:], disks)
						rows = append(rows, fixture{Mode: 1, Err: code, Offset: offset, Count: 20, Data: data})
					}
				}
			}
		}
	}
	for _, present := range []int{0, 1} {
		for code := range 4 {
			for _, length := range []int{0, 3, 4, 15, 20, 55, 56, 57} {
				data := bytes.Repeat([]byte{0xff}, max(length, 4))
				binary.LittleEndian.PutUint32(data, 0x06064b50)
				rows = append(rows, fixture{Mode: 2, Err: code, Present: present, Count: length, Offset: -8, Data: data[:length]})
			}
		}
	}
	return rows
}

func sample(rng *rand.Rand, i int) fixture {
	mode := i % 3
	var c fixture
	c.Mode = mode
	switch mode {
	case 0:
		c.Data = make([]byte, rng.Intn(145))
		rng.Read(c.Data)
		for range rng.Intn(4) {
			if len(c.Data) >= 22 {
				putSignature(c.Data, rng.Intn(len(c.Data)-21), uint16(rng.Intn(145)))
			}
		}
	case 1:
		c.Offset, c.Err = int64(rng.Uint64()), rng.Intn(4)
		c.Data = make([]byte, 20)
		rng.Read(c.Data)
		if rng.Intn(2) == 0 {
			binary.LittleEndian.PutUint32(c.Data, 0x07064b50)
			binary.LittleEndian.PutUint32(c.Data[4:], uint32(rng.Intn(2)))
			binary.LittleEndian.PutUint32(c.Data[16:], uint32(rng.Intn(3)))
		}
		c.Data = c.Data[:rng.Intn(21)]
		c.Count = rng.Intn(21)
	case 2:
		c.Offset, c.Err, c.Present = int64(rng.Uint64()), rng.Intn(4), rng.Intn(2)
		c.Data = make([]byte, 56)
		rng.Read(c.Data)
		if rng.Intn(2) == 0 {
			binary.LittleEndian.PutUint32(c.Data, 0x06064b50)
		}
		c.Data = c.Data[:rng.Intn(57)]
		c.Count = rng.Intn(57)
	}
	return c
}

func main() {
	f, err := os.CreateTemp("", "golean-zip-directory-records-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, c.Mode, " ", c.Offset, " ", c.Err, " ", c.Present)
			for _, value := range c.Data {
				fmt.Fprint(&input, " ", value)
			}
			fmt.Fprintln(&input)
		}
		for i, result := range check.LeanRows("godiff-zip-directory-records", len(rows), &input) {
			rows[i].Want = result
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
				rows[i] = sample(rng, block*len(rows)+i)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_DIRECTORY_RECORDS", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanDirectoryRecords",
		"difftest/archive/zip/directory-records/testdata/records_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
