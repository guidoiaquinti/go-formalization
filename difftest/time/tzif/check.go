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
	Name string
	Data []byte
	Want string
}

type section struct {
	utc, standard []byte
	seconds       []int64
	indices       []byte
	offsets       []int32
	abbreviations []byte
	abbrIndex     []byte
	leaps         int
}

func emitSection(s section, version byte, width int) []byte {
	buf := make([]byte, 44)
	copy(buf, "TZif")
	buf[4] = version
	for i, count := range []int{len(s.utc), len(s.standard), s.leaps, len(s.seconds), len(s.offsets), len(s.abbreviations)} {
		binary.BigEndian.PutUint32(buf[20+i*4:], uint32(count))
	}
	for _, value := range s.seconds {
		if width == 4 {
			buf = binary.BigEndian.AppendUint32(buf, uint32(value))
		} else {
			buf = binary.BigEndian.AppendUint64(buf, uint64(value))
		}
	}
	buf = append(buf, s.indices...)
	for i, offset := range s.offsets {
		buf = binary.BigEndian.AppendUint32(buf, uint32(offset))
		buf = append(buf, byte(i*2), s.abbrIndex[i])
	}
	buf = append(buf, s.abbreviations...)
	buf = append(buf, make([]byte, s.leaps*(width+4))...)
	buf = append(buf, s.standard...)
	return append(buf, s.utc...)
}

func makeFile(s section, version byte, tail string) []byte {
	if version == 0 {
		return append(emitSection(s, 0, 4), tail...)
	}
	first := section{seconds: []int64{1}, indices: []byte{0}, offsets: []int32{-999},
		abbreviations: []byte("ignored"), abbrIndex: []byte{0}, standard: []byte{1}, leaps: 1}
	return append(append(emitSection(first, version, 4), emitSection(s, version, 8)...), tail...)
}

func boundaries() []fixture {
	var out []fixture
	for _, version := range []byte{0, '2', '3'} {
		for _, times := range [][]int64{nil, {-4}, {946684801}, {-4, 946684800, 946684801}, {math.MinInt32, math.MaxInt32}, {math.MinInt64, math.MaxInt64}} {
			s := section{seconds: times, indices: make([]byte, len(times)), offsets: []int32{-1, 32},
				abbrIndex: []byte{0, 3}, abbreviations: []byte("AA\x00B\xff"), utc: []byte{5, 0}, standard: []byte{0, 2, 1}, leaps: 1}
			if len(times) > 1 {
				s.indices[1] = 1
			}
			for _, tail := range []string{"", "not an extension", "\n!\n", "\nUTC0\n", "\nEST5EDT\n"} {
				data := makeFile(s, version, tail)
				out = append(out, fixture{"test\x00\xff", data, ""})
				for i := 0; i < len(data); i++ {
					out = append(out, fixture{"short", data[:i], ""})
				}
			}
			s.abbrIndex[0] = 255
			out = append(out, fixture{"bad abbreviation", makeFile(s, version, ""), ""})
			s.abbrIndex[0] = 0
			if len(times) != 0 {
				s.indices[0] = 255
				out = append(out, fixture{"invalid zone index", makeFile(s, version, ""), ""})
			}
		}
		matchingZone := section{offsets: []int32{0}, abbreviations: []byte("UTC\x00"), abbrIndex: []byte{0}}
		out = append(out, fixture{"cached identical zone", makeFile(matchingZone, version, "\nUTC0\n"), ""})
		out = append(out, fixture{"zero zones", makeFile(section{}, version, ""), ""})
		badVersion := makeFile(section{}, version, "")
		badVersion[4] = '1'
		out = append(out, fixture{"bad version", badVersion, ""})
		badMagic := makeFile(section{}, version, "")
		badMagic[0] = 'X'
		out = append(out, fixture{"bad magic", badMagic, ""})
	}
	return out
}

func sample(rng *rand.Rand) fixture {
	s := section{seconds: make([]int64, rng.Intn(6)), offsets: []int32{int32(rng.Uint32()), int32(rng.Uint32())},
		abbrIndex: []byte{0, 3}, abbreviations: []byte("AA\x00B\xff"), leaps: rng.Intn(3)}
	s.indices = make([]byte, len(s.seconds))
	for i := range s.seconds {
		s.seconds[i] = int64(rng.Uint64())
		if i%2 == 0 {
			s.seconds[i] = 946684800 + int64(rng.Intn(7)-3)
		}
		s.indices[i] = byte(rng.Intn(2))
	}
	s.standard = make([]byte, rng.Intn(6))
	s.utc = make([]byte, rng.Intn(6))
	rng.Read(s.standard)
	rng.Read(s.utc)
	if rng.Intn(5) == 0 {
		s.abbrIndex[0] = 6
	}
	data := makeFile(s, []byte{0, '2', '3'}[rng.Intn(3)], []string{"\n!\n", "\n!?\n", "tail", "", "\nUTC0\n", "\nEST5EDT\n", "\nAEST-10AEDT,M10.1.0,M4.1.0/3\n"}[rng.Intn(7)])
	switch rng.Intn(5) {
	case 0:
		data = data[:rng.Intn(len(data))]
	case 1:
		data[4] = '4'
	}
	return fixture{Name: "random", Data: data}
}

func main() {
	f, err := os.CreateTemp("", "golean-time-tzif-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, 946684800, " ", len(c.Name))
			for _, value := range []byte(c.Name) {
				fmt.Fprint(&input, " ", value)
			}
			for _, value := range c.Data {
				fmt.Fprint(&input, " ", value)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-tzif", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean TZif rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = sample(rng)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_TZIF", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanTZif", "difftest/time/tzif/testdata/export_test.go",
		"difftest/time/tzif/testdata/tzif_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
