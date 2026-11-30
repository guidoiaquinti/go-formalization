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
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Header                           [30]byte
	Offset, Compressed, Uncompressed int64
	Name, Status, Want               string
	Flags                            uint16
	Profile                          int
}

func initFixture(c fixture, nameBytes, extraBytes uint16) fixture {
	binary.LittleEndian.PutUint32(c.Header[:], 0x04034b50)
	binary.LittleEndian.PutUint16(c.Header[26:], nameBytes)
	binary.LittleEndian.PutUint16(c.Header[28:], extraBytes)
	if c.Status == "format" {
		c.Header[1] ^= 1
	}
	switch {
	case c.Status != "ok":
		c.Want = c.Status
	case strings.HasSuffix(c.Name, "/"):
		c.Want = "directory eof"
		if c.Uncompressed != 0 {
			c.Want = "directory format"
		}
	case c.Profile == 0:
		c.Want = "algorithm"
	default:
		start := c.Offset + 30 + int64(nameBytes) + int64(extraBytes)
		descriptor := "none"
		if c.Flags&8 != 0 {
			descriptor = fmt.Sprintf("%d 16", start+c.Compressed)
		}
		c.Want = fmt.Sprintf("checksum %d %d %d %s", c.Profile, start, c.Compressed, descriptor)
	}
	return c
}

func main() {
	file, err := os.CreateTemp("", "golean-zip-file-open-*.gob")
	must(err)
	defer os.Remove(file.Name())
	out := bufio.NewWriter(file)
	enc := gob.NewEncoder(out)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			must(enc.Encode(c))
			failed := 0
			if c.Status == "read" {
				failed = 1
			}
			fmt.Fprint(&input, c.Offset, " ", c.Compressed, " ", c.Uncompressed, " ", failed, " ", c.Flags, " ", c.Profile)
			for _, b := range c.Header {
				fmt.Fprint(&input, " ", b)
			}
			for i := range len(c.Name) {
				fmt.Fprint(&input, " ", c.Name[i])
			}
			fmt.Fprintln(&input)
		}
		for i, result := range check.LeanRows("godiff-zip-file-open", len(cases), &input) {
			if result != cases[i].Want {
				log.Fatalf("%s case %d: Lean got %q, want %q", label, i, result, cases[i].Want)
			}
		}
		fmt.Printf("%s: %d reader setups agree with Lean\n", label, len(cases))
	}
	names := []string{"", "regular", "nested/file", "directory/", "/"}
	statuses := []string{"ok", "read", "format"}
	var boundaries []fixture
	for _, name := range names {
		for _, status := range statuses {
			for profile := range 3 {
				for _, flags := range []uint16{0, 7, 8, 0xffff} {
					for _, size := range []int64{0, 1, 65535} {
						for _, unpacked := range []int64{0, 1} {
							c := fixture{Offset: 17, Name: name, Status: status, Flags: flags, Profile: profile,
								Compressed: size, Uncompressed: unpacked}
							boundaries = append(boundaries, initFixture(c, 256, 65535))
						}
					}
				}
			}
		}
	}
	compare("boundaries", boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				var header [30]byte
				_, err := rng.Read(header[:])
				must(err)
				c := fixture{Header: header, Offset: rng.Int63n(1 << 61), Compressed: rng.Int63n(1 << 61),
					Uncompressed: int64(rng.Intn(2)), Name: names[rng.Intn(len(names))],
					Status: statuses[rng.Intn(len(statuses))], Flags: uint16(rng.Uint32()), Profile: rng.Intn(3)}
				cases[i] = initFixture(c, uint16(rng.Uint32()), uint16(rng.Uint32()))
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), cases)
		}
	}
	must(out.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_FILE_OPEN", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanFileOpen", "difftest/archive/zip/file-open/testdata/file_open_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
