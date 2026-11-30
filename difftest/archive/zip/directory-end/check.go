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
	Mode, Fallback int
	Data           []byte
	Want           string
}

func footer(disk, dirDisk, before, records uint16, size, offset uint32, comment []byte) []byte {
	data := binary.LittleEndian.AppendUint32(nil, 0x06054b50)
	for _, v := range []uint16{disk, dirDisk, before, records} {
		data = binary.LittleEndian.AppendUint16(data, v)
	}
	data = binary.LittleEndian.AppendUint32(data, size)
	data = binary.LittleEndian.AppendUint32(data, offset)
	data = binary.LittleEndian.AppendUint16(data, uint16(len(comment)))
	return append(data, comment...)
}

func archive64(size, offset uint64, kind int) []byte {
	data := make([]byte, 130)
	if kind != 1 {
		binary.LittleEndian.PutUint32(data[130-76:], 0x06064b50)
	}
	binary.LittleEndian.PutUint32(data[130-76+16:], 11)
	binary.LittleEndian.PutUint32(data[130-76+20:], 12)
	for i, v := range []uint64{13, 14, size, offset} {
		binary.LittleEndian.PutUint64(data[130-76+24+i*8:], v)
	}
	if kind != 2 {
		binary.LittleEndian.PutUint32(data[110:], 0x07064b50)
	}
	binary.LittleEndian.PutUint64(data[118:], 54)
	binary.LittleEndian.PutUint32(data[126:], 1)
	return append(data, footer(1, 2, 3, 0xffff, 0, 0, nil)...)
}

func archive32(size, offset uint32, comment []byte, fallback bool) []byte {
	prefix := make([]byte, 200)
	if fallback {
		binary.LittleEndian.PutUint32(prefix[offset:], 0x02014b50)
	}
	return append(prefix, footer(1, 2, 3, 4, size, offset, comment)...)
}

func main() {
	file, err := os.CreateTemp("", "go-lean-directory-end-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, c.Mode, " ", c.Fallback)
			for _, b := range c.Data {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-zip-directory-end", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d directory end fixtures\n", label, len(rows))
	}
	var fixed []fixture
	for mode := range 3 {
		fixed = append(fixed, fixture{Mode: mode}, fixture{Mode: mode, Data: make([]byte, 24)})
		for _, n := range []int{0, 5, 1002, 1003, 65535} {
			fixed = append(fixed, fixture{Mode: mode, Fallback: 1, Data: archive32(40, 80, bytes.Repeat([]byte{0xff}, n), true)})
		}
		for _, size := range []uint64{0, 54, 55, math.MaxInt64, math.MaxInt64 + 1} {
			for kind := range 3 {
				fixed = append(fixed, fixture{Mode: mode, Data: archive64(size, 5, kind)})
			}
		}
		shorter := append(archive32(3, 5, nil, false), footer(0, 0, 0, 0, 0, 0, []byte{7})...)
		fixed = append(fixed, fixture{Mode: mode, Data: shorter[:len(shorter)-1]})
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				mode := rng.Intn(3)
				offset := uint32(rng.Intn(97))
				size := uint32(rng.Intn(240))
				comment := make([]byte, rng.Intn(12))
				rng.Read(comment)
				fallback := rng.Intn(2) == 0 && size+offset < 200
				data := archive32(size, offset, comment, fallback)
				if i%4 == 0 {
					data = archive64(uint64(rng.Intn(80)), uint64(rng.Intn(54)), rng.Intn(3))
					fallback = false
				} else if i%4 == 1 {
					data = data[:len(data)-1]
					fallback = false
				}
				rows[i] = fixture{Mode: mode, Data: data}
				if fallback {
					rows[i].Fallback = 1
				}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_DIRECTORY_END", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanDirectoryEnd", "difftest/archive/zip/directory-end/testdata/end_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
