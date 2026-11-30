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
	Data []byte
	Want string
}

func field(tag uint16, data []byte) []byte {
	buf := binary.LittleEndian.AppendUint16(nil, tag)
	buf = binary.LittleEndian.AppendUint16(buf, uint16(len(data)))
	return append(buf, data...)
}

func extras(kind int, value uint64) []byte {
	unix := field(13, binary.LittleEndian.AppendUint32(make([]byte, 4), uint32(value)))
	ext := field(0x5455, binary.LittleEndian.AppendUint32([]byte{1}, uint32(value>>32)))
	ntfs := field(10, append(make([]byte, 4), field(1, append(binary.LittleEndian.AppendUint64(nil, value), make([]byte, 16)...))...))
	zip := field(1, binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64(nil, value), value+1), value-1))
	switch kind {
	case 0:
		return nil
	case 1:
		return zip
	case 2:
		return field(1, zip[4:12])
	case 3:
		return unix
	case 4:
		return ext
	case 5:
		return ntfs
	case 6:
		return append(append(ntfs, unix...), ext...)
	case 7:
		return append(ext, 0, 0, 20, 0, 1)
	case 8:
		return append(field(10, []byte{0, 0, 0, 0, 1, 0, 24, 0, 0}), unix...)
	default:
		return append(ext, zip...)
	}
}

func record(mask int, attrs uint32, flags, date, clock uint16, name, extra, comment []byte) []byte {
	data := make([]byte, 46)
	binary.LittleEndian.PutUint32(data, 0x02014b50)
	binary.LittleEndian.PutUint16(data[4:], 0x311)
	binary.LittleEndian.PutUint16(data[6:], 20)
	binary.LittleEndian.PutUint16(data[8:], flags)
	binary.LittleEndian.PutUint16(data[10:], 8)
	binary.LittleEndian.PutUint16(data[12:], clock)
	binary.LittleEndian.PutUint16(data[14:], date)
	binary.LittleEndian.PutUint32(data[16:], 0x11223344)
	for i, off := range []int{20, 24, 42} {
		value := uint32(7 + i)
		if mask&(1<<i) != 0 {
			value = math.MaxUint32
		}
		binary.LittleEndian.PutUint32(data[off:], value)
	}
	for i, n := range []int{len(name), len(extra), len(comment)} {
		binary.LittleEndian.PutUint16(data[28+2*i:], uint16(n))
	}
	binary.LittleEndian.PutUint32(data[38:], attrs)
	return append(append(append(data, name...), extra...), comment...)
}

func main() {
	file, err := os.CreateTemp("", "go-lean-directory-header-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, 0)
			for _, b := range c.Data {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-zip-directory-header", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d central header rows\n", label, len(rows))
	}
	var fixed []fixture
	for mask := range 8 {
		for kind := range 10 {
			for _, datum := range []uint64{0, 116444736009876543, math.MaxInt64, math.MaxUint64} {
				data := record(mask, 55, 0x0800, 33, 0x800, []byte("xé"), extras(kind, datum), []byte{0xff, 0})
				fixed = append(fixed, fixture{Data: data})
				for _, n := range []int{0, 1, 45, 46, len(data) - 1} {
					fixed = append(fixed, fixture{Data: data[:n]})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		opaque := func() []byte { b := make([]byte, rng.Intn(13)); rng.Read(b); return b }
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				extra := extras(rng.Intn(10), rng.Uint64())
				if i%4 == 0 {
					extra = append(extra, opaque()...)
				}
				date, clock := uint16(rng.Uint32()), uint16(rng.Uint32())
				if i%4 == 1 {
					date, clock = 0, 0
				}
				data := record(rng.Intn(8), rng.Uint32(), uint16(rng.Uint32()), date, clock, opaque(), extra, opaque())
				if i%7 == 0 {
					data = data[:rng.Intn(len(data))]
				}
				if len(data) > 0 && i%7 == 1 {
					data[0] = 0
				}
				rows[i] = fixture{Data: data}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_DIRECTORY_HEADER", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanDirectoryHeader", "difftest/archive/zip/directory-header/testdata/header_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
