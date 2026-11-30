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
	Name, Want           string
	Wide                 uint64
	Legacy, Attrs        uint32
	Creator, Date, Clock uint16
	Seconds              int64
	Nanos                int32
	Modified             bool
}

func dateFor(c fixture) time.Time {
	if c.Modified {
		return time.Unix(c.Seconds, int64(c.Nanos)).UTC()
	}
	return time.Date(1980+int(c.Date>>9), time.Month(c.Date>>5&15), int(c.Date&31),
		int(c.Clock>>11), int(c.Clock>>5&63), int(c.Clock&31)*2, 0, time.UTC)
}

func main() {
	file, err := os.CreateTemp("", "zip-header-string-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			clock := dateFor(c)
			y, m, d := clock.Date()
			h, min, s := clock.Clock()
			fmt.Fprint(&input, c.Legacy, " ", c.Wide, " ", c.Creator, " ", c.Attrs, " ", y, " ", int(m), " ", d, " ", h, " ", min, " ", s)
			for _, b := range []byte(c.Name) {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, result := range check.LeanRows("godiff-zip-header-string", len(rows), &input) {
			rows[i].Want = result
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d header string cases\n", label, len(rows))
	}
	times := []fixture{
		{},
		{Date: 0xffff, Clock: 0xffff},
		{Seconds: 0, Nanos: 999999999, Modified: true},
		{Seconds: time.Date(-1, 12, 31, 1, 2, 3, 0, time.UTC).Unix(), Modified: true},
		{Seconds: time.Date(10000, 1, 1, 9, 8, 7, 0, time.UTC).Unix(), Modified: true},
	}
	modes := []struct {
		creator uint16
		attr    uint32
	}{
		{0, 0}, {0, 17}, {3 << 8, 0x41ed0000}, {3 << 8, 0x81a40000}, {19 << 8, 0x2fff0000}, {20 << 8, 0xffffffff},
	}
	var fixed []fixture
	for _, name := range []string{"", "/", "x/y", "x/\xff\x00/", "x/é"} {
		for _, size := range []uint64{0, 1, math.MaxUint32, math.MaxInt64, math.MaxInt64 + 1, math.MaxUint64} {
			for _, mode := range modes {
				for _, timestamp := range times {
					c := timestamp
					c.Name, c.Wide, c.Legacy, c.Creator, c.Attrs = name, size, math.MaxUint32, mode.creator, mode.attr
					fixed = append(fixed, c)
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				data := make([]byte, rng.Intn(20))
				rng.Read(data)
				if i%4 == 0 {
					data = append(data, '/')
				}
				mode := modes[rng.Intn(len(modes))]
				wide := rng.Uint64()
				if i%3 == 0 {
					wide = 0
				}
				rows[i] = fixture{Name: string(data), Wide: wide, Legacy: rng.Uint32(), Creator: mode.creator, Attrs: rng.Uint32(),
					Date: uint16(rng.Uint32()), Clock: uint16(rng.Uint32()), Seconds: rng.Int63n(900000000000) - 450000000000,
					Nanos: rng.Int31n(1000000000), Modified: rng.Intn(2) != 0}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_HEADER_STRING", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanHeaderString", "difftest/archive/zip/header-string/testdata/string_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
