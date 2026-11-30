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

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type entry struct {
	Creator, Version, Flags, Method, Clock, Date uint16
	CRC, External                                uint32
	Compressed, Uncompressed, Offset             uint64
	Name, Extra, Comment                         []byte
}

type fixture struct {
	Closed, Last, Failure bool
	Offset                int64
	Limit                 int
	Comment               []byte
	Entries               []entry
	Want                  string
}

func main() {
	file, err := os.CreateTemp("", "go-lean-zip-writer-close-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		writeBytes := func(data []byte) {
			for _, b := range data {
				fmt.Fprint(&input, " ", b)
			}
		}
		for _, c := range rows {
			fmt.Fprint(&input, bit(c.Closed), " -2 ", bit(c.Last), " -2 ", bit(c.Failure), " -2 ", c.Offset, " -2 ", c.Limit, " -2")
			writeBytes(c.Comment)
			for _, h := range c.Entries {
				fmt.Fprint(&input, " -2 ", h.Creator, " ", h.Version, " ", h.Flags, " ", h.Method, " ", h.Clock, " ", h.Date, " ", h.CRC, " ", h.Compressed, " ", h.Uncompressed, " ", h.Offset, " ", h.External, " -3")
				writeBytes(h.Name)
				fmt.Fprint(&input, " -3")
				writeBytes(h.Extra)
				fmt.Fprint(&input, " -3")
				writeBytes(h.Comment)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-zip-writer-close", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d writer close cases\n", label, len(rows))
	}
	var fixed []fixture
	for state := range 8 {
		for _, offset := range []int64{0, math.MaxUint32 - 1, math.MaxUint32, math.MaxUint32 + 1} {
			for _, limit := range []int{-1, 0, 1, 20, 46, 67, 126, 200} {
				for mask := range 8 {
					h := entry{Creator: 20, Version: 21, Flags: 3, Method: 8, Clock: 15, Date: 33, CRC: 123, External: 17, Name: []byte{0x41, 0x00, 0xff}, Extra: []byte{5, 0, 0, 0}, Comment: []byte{0x39}}
					if mask&1 != 0 {
						h.Compressed = math.MaxUint32
					}
					if mask&2 != 0 {
						h.Uncompressed = math.MaxUint32 + 1
					}
					if mask&4 != 0 {
						h.Offset = math.MaxUint32
					}
					entries := []entry{h, h}
					if mask == 0 {
						entries = nil
					}
					fixed = append(fixed, fixture{Closed: state&1 != 0, Last: state&2 != 0, Failure: state&4 != 0, Offset: offset, Limit: limit, Comment: []byte{0x00, 0xff}, Entries: entries})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		payload := func() []byte {
			d := make([]byte, rng.Intn(7))
			rng.Read(d)
			return d
		}
		size := func() uint64 {
			if rng.Intn(3) == 0 {
				return uint64(rng.Uint32())
			}
			return rng.Uint64()
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				c := fixture{Closed: rng.Intn(8) == 0, Last: rng.Intn(2) == 0, Failure: rng.Intn(8) == 0,
					Offset: int64(rng.Uint32()), Limit: -1, Comment: payload()}
				if i%3 == 0 {
					c.Limit = rng.Intn(180)
				}
				for j := rng.Intn(4); j > 0; j-- {
					c.Entries = append(c.Entries, entry{
						Creator: uint16(rng.Uint32()), Version: uint16(rng.Uint32()), Flags: uint16(rng.Uint32()),
						Method: uint16(rng.Uint32()), Clock: uint16(rng.Uint32()), Date: uint16(rng.Uint32()),
						CRC: rng.Uint32(), External: rng.Uint32(), Compressed: size(), Uncompressed: size(), Offset: size(),
						Name: payload(), Extra: payload(), Comment: payload(),
					})
				}
				rows[i] = c
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_WRITER_CLOSE", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanWriterClose", "difftest/archive/zip/writer-close/testdata/close_test.go"))
}

func bit(value bool) int {
	if value {
		return 1
	}
	return 0
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
