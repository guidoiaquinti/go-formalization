package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Wall, Ext                 uint64
	UTC                       bool
	Offset, LocalOffset, Size int
	Back, Data                []byte
	Want                      string
}

func record(ver byte, sec uint64, nanos uint32, mins int16, rem int8) []byte {
	b := binary.BigEndian.AppendUint64([]byte{ver}, sec)
	b = binary.BigEndian.AppendUint32(b, nanos)
	b = binary.BigEndian.AppendUint16(b, uint16(mins))
	if ver == 2 {
		b = append(b, byte(rem))
	}
	return b
}

func main() {
	f, err := os.CreateTemp("", "golean-time-binary-format-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			utc := 0
			if c.UTC {
				utc = 1
			}
			fmt.Fprint(&input, c.Wall, " ", c.Ext, " ", utc, " ", c.Offset, " ", c.LocalOffset, " ", c.Size, " ", len(c.Back))
			for _, stream := range [][]byte{c.Back, c.Data} {
				for _, b := range stream {
					fmt.Fprint(&input, " ", b)
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-binary-format", len(rows), &input) {
			c := rows[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(rows))
	}
	var fixed []fixture
	offs := []int{math.MinInt, -32769 * 60, -32768 * 60, -119, -61, -60, -59, -1, 0, 1, 59, 60, 61, 32767*60 + 59, 32768 * 60, math.MaxInt}
	for i, offset := range offs {
		for j, data := range [][]byte{nil, {3}, {1}, {2}, record(1, 0, 0, -1, 0), record(2, 7, 9, 0, -57),
			record(2, math.MaxUint64, 999999999, 17, 12), record(1, 1<<63, 987, 1, 0)} {
			for _, cap := range []int{0, 14, 15, 16, 17, 19, 26, 40} {
				for _, utc := range []bool{false, true} {
					fixed = append(fixed, fixture{Wall: uint64(i+1) * 1234567, Ext: 1<<63 + uint64(j), UTC: utc, Offset: offset,
						LocalOffset: offs[(i+j)%len(offs)], Size: i % (cap + 1), Back: bytes.Repeat([]byte{0xa5}, cap), Data: data})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			minute := int16(rng.Uint32())
			rem := int8(rng.Intn(119) - 59)
			ver := byte(2)
			if i%2 == 0 {
				ver = 1
				rem = 0
			}
			data := record(ver, rng.Uint64(), rng.Uint32()%1000000000, minute, rem)
			if i%7 == 0 {
				data = data[:rng.Intn(len(data))]
			}
			if i%11 == 0 && len(data) != 0 {
				data[0] = 3
			}
			back := make([]byte, rng.Intn(35))
			rng.Read(back)
			off := int(rng.Uint64())
			if i%2 == 0 {
				off = rng.Intn(4000000) - 2000000
			}
			local := int(minute)*60 + int(rem)
			if i%3 == 0 {
				local = 0
			}
			rows[i] = fixture{Wall: rng.Uint64(), Ext: rng.Uint64(), UTC: i%4 == 0, Offset: off, LocalOffset: local,
				Size: rng.Intn(len(back) + 1), Back: back, Data: data}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_BINARY_FORMAT", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanBinaryFormat", "difftest/time/binary-format/testdata/export_test.go",
		"difftest/time/binary-format/testdata/binary_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
