package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Header [30]byte
	Offset int64
	Size   int64
	Status string
	Start  int64
	Length int64
}

func makeFixture(header [30]byte, offset, size int64, name, extra uint16, status string) fixture {
	binary.LittleEndian.PutUint32(header[:], 0x04034b50)
	binary.LittleEndian.PutUint16(header[26:], name)
	binary.LittleEndian.PutUint16(header[28:], extra)
	if status == "format" {
		header[3] ^= 1
	}
	c := fixture{Header: header, Offset: offset, Size: size, Status: status}
	if status == "ok" {
		c.Start = offset + 30 + int64(name) + int64(extra)
		c.Length = size
	}
	return c
}

func main() {
	file, err := os.CreateTemp("", "golean-zip-open-raw-*.gob")
	must(err)
	defer os.Remove(file.Name())
	out := bufio.NewWriter(file)
	enc := gob.NewEncoder(out)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			must(enc.Encode(c))
			failure := 0
			if c.Status == "read" {
				failure = 1
			}
			fmt.Fprint(&input, c.Offset, " ", c.Size, " ", failure)
			for _, b := range c.Header {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-zip-open-raw", len(cases), &input) {
			c := cases[i]
			if want := fmt.Sprintf("%s %d %d", c.Status, c.Start, c.Length); got != want {
				log.Fatalf("%s case %d: Lean got %q, want %q", label, i, got, want)
			}
		}
		fmt.Printf("%s: %d raw section cases agree with Lean\n", label, len(cases))
	}
	statuses := []string{"ok", "format", "read"}
	var boundary []fixture
	for _, offset := range []int64{0, 1, 37, 1 << 40} {
		for _, field := range []uint16{0, 1, 255, 256, 65535} {
			for _, size := range []int64{0, 1, 15, 16, 17, 1 << 40} {
				for _, status := range statuses {
					boundary = append(boundary, makeFixture([30]byte{}, offset, size, field, 65535-field, status))
				}
			}
		}
	}
	compare("boundaries", boundary)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				var header [30]byte
				_, err := rng.Read(header[:])
				must(err)
				size := int64(rng.Intn(64))
				if i%3 == 0 {
					size = rng.Int63n(1 << 61)
				}
				cases[i] = makeFixture(header, rng.Int63n(1<<61), size, uint16(rng.Uint32()), uint16(rng.Uint32()), statuses[rng.Intn(len(statuses))])
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_OPEN_RAW", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanOpenRaw", "difftest/archive/zip/open-raw/testdata/open_raw_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
