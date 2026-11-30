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
	Header [30]byte
	Offset int64
	Status string
	Want   int64
	Body   int64
}

func newFixture(header [30]byte, offset int64, name, extra uint16, status string) fixture {
	binary.LittleEndian.PutUint32(header[:], 0x04034b50)
	binary.LittleEndian.PutUint16(header[26:], name)
	binary.LittleEndian.PutUint16(header[28:], extra)
	if status == "format" {
		header[0] ^= 1
	}
	c := fixture{Header: header, Offset: offset, Status: status}
	if status == "ok" {
		c.Body = 30 + int64(name) + int64(extra)
		c.Want = offset + c.Body
	}
	return c
}

func main() {
	f, err := os.CreateTemp("", "golean-zip-data-offset-*.gob")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			must(enc.Encode(c))
			failure := 0
			if c.Status == "read" {
				failure = 1
			}
			fmt.Fprint(&input, c.Offset, " ", failure)
			for _, b := range c.Header {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-zip-data-offset", len(cases), &input) {
			c := cases[i]
			if want := fmt.Sprintf("%s %d | %s %d", c.Status, c.Want, c.Status, c.Body); got != want {
				log.Fatalf("%s case %d: Lean got %q, want %q", label, i, got, want)
			}
		}
		fmt.Printf("%s: %d ZIP local headers agree with Lean\n", label, len(cases))
	}
	statuses := []string{"ok", "format", "read"}
	var boundary []fixture
	for _, offset := range []int64{0, 1, 37, math.MaxInt64 - 30, math.MaxInt64} {
		for _, name := range []uint16{0, 1, 255, 256, 65535} {
			for _, extra := range []uint16{0, 1, 255, 256, 65535} {
				for _, status := range statuses {
					c := newFixture([30]byte{}, offset, name, extra, status)
					if status == "read" {
						c.Header[0] ^= 1 // The reader error takes priority over the signature.
					}
					boundary = append(boundary, c)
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
				cases[i] = newFixture(header, rng.Int63(), uint16(rng.Uint32()), uint16(rng.Uint32()), statuses[rng.Intn(len(statuses))])
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_DATA_OFFSET", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanDataOffset", "difftest/archive/zip/data-offset/testdata/data_offset_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
