package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Previous, Duplicate, Compressor, FailAt, NonUTF8, LongName, ExtraLength int
	Creator, Version, Flags, OldDate, OldTime                               uint16
	C32, U32                                                                uint32
	C64, U64                                                                uint64
	HasTime                                                                 bool
	Seconds                                                                 int64
	Offset                                                                  int
	Name, Comment, Want                                                     string
}

func main() {
	file, err := os.CreateTemp("", "go-lean-zip-create-header-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			d := time.Unix(c.Seconds, 12345).In(time.FixedZone("fixture", c.Offset))
			y, m, day := d.Date()
			h, min, s := d.Clock()
			write := func(raw string) {
				for _, b := range []byte(raw) {
					fmt.Fprint(&input, " ", b)
				}
			}
			fmt.Fprint(&input, c.Previous, " ", c.Duplicate, " ", c.Compressor, " ", c.FailAt, " ", c.NonUTF8, " ", c.LongName, " ", c.ExtraLength,
				" ", c.Creator, " ", c.Version, " ", c.Flags, " ", 99, " ", c.OldDate, " ", c.OldTime, " ", c.C32, " ", c.U32, " ", c.C64, " ", c.U64,
				" ", bit(c.HasTime), " ", c.Seconds, " ", y, " ", int(m), " ", day, " ", h, " ", min, " ", s, " -2")
			write(c.Name)
			fmt.Fprint(&input, " -2")
			write(c.Comment)
			fmt.Fprintln(&input)
		}
		for i, result := range check.LeanRows("godiff-zip-create-header", len(rows), &input) {
			rows[i].Want = result
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d CreateHeader rows\n", label, len(rows))
	}
	var fixed []fixture
	defaults := fixture{Creator: 0x301, Version: 63, Flags: 0xffff, OldDate: 17, OldTime: 19, C32: 12, U32: 15, C64: 1 << 32, U64: 1 << 33, Offset: 19800}
	for previous := range 4 {
		for duplicate := range 2 {
			for comp := range 3 {
				for stage := range 5 {
					for _, name := range []string{"a", "é", "dir/"} {
						for timeMode := range 2 {
							c := defaults
							c.Previous, c.Duplicate, c.Compressor, c.FailAt = previous, duplicate, comp, stage
							c.Name, c.HasTime, c.Seconds = name, timeMode == 1, -123456789
							c.NonUTF8 = timeMode
							fixed = append(fixed, c)
						}
					}
				}
			}
		}
	}
	for _, size := range []int{65526, 65527, 65535, 65536} {
		for _, long := range []int{0, 1} {
			c := defaults
			c.Name, c.HasTime, c.Seconds = "edge", true, 315532800
			c.ExtraLength, c.LongName, c.Compressor = size, long, 1
			fixed = append(fixed, c)
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		opaque := func() string { b := make([]byte, rng.Intn(10)); rng.Read(b); return string(b) }
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				name := opaque()
				if i%4 == 0 {
					name += "/"
				} else if i%4 == 1 {
					name += "é"
				}
				rows[i] = fixture{
					Previous: rng.Intn(4), Duplicate: rng.Intn(2), Compressor: rng.Intn(3), FailAt: rng.Intn(5), NonUTF8: rng.Intn(2),
					ExtraLength: rng.Intn(13), Creator: uint16(rng.Uint32()), Version: uint16(rng.Uint32()), Flags: uint16(rng.Uint32()),
					OldTime: uint16(rng.Uint32()), OldDate: uint16(rng.Uint32()), C32: rng.Uint32(), U32: rng.Uint32(), C64: rng.Uint64(), U64: rng.Uint64(),
					HasTime: rng.Intn(2) == 0, Seconds: rng.Int63n(20000000000) - 10000000000, Offset: rng.Intn(86400) - 43200, Name: name, Comment: opaque(),
				}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_CREATE_HEADER", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanCreateHeader", "difftest/archive/zip/create-header/testdata/create_test.go"))
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
