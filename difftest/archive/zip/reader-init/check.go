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
	Mode, Prefix, Count int
	Strict, Wide        bool
	Names               []string
	Data                []byte
	Want                string
}

func serialize(c fixture) []byte {
	dir := []byte{}
	for i, name := range c.Names {
		h := make([]byte, 46)
		binary.LittleEndian.PutUint32(h, 0x02014b50)
		binary.LittleEndian.PutUint16(h[28:], uint16(len(name)))
		binary.LittleEndian.PutUint32(h[42:], uint32(3+i))
		dir = append(append(dir, h...), name...)
	}
	if c.Mode == 1 {
		h := make([]byte, 46)
		binary.LittleEndian.PutUint32(h, 0x02014b50)
		binary.LittleEndian.PutUint16(h[28:], 200)
		dir = append(dir, h...)
	}
	archive := append(make([]byte, c.Prefix+20), dir...)
	count := c.Count
	if c.Wide {
		small := make([]byte, 76)
		binary.LittleEndian.PutUint32(small, 0x06064b50)
		binary.LittleEndian.PutUint64(small[4:], 44)
		binary.LittleEndian.PutUint64(small[24:], uint64(count+65536))
		binary.LittleEndian.PutUint64(small[32:], uint64(count+65536))
		binary.LittleEndian.PutUint64(small[40:], uint64(len(dir)))
		binary.LittleEndian.PutUint64(small[48:], 20)
		binary.LittleEndian.PutUint32(small[56:], 0x07064b50)
		binary.LittleEndian.PutUint64(small[64:], uint64(len(archive)))
		binary.LittleEndian.PutUint32(small[72:], 1)
		archive = append(archive, small...)
		count = 65535
	}
	end := make([]byte, 54)
	binary.LittleEndian.PutUint32(end, 0x06054b50)
	binary.LittleEndian.PutUint16(end[8:], uint16(count))
	binary.LittleEndian.PutUint16(end[10:], uint16(count))
	binary.LittleEndian.PutUint32(end[12:], uint32(len(dir)))
	binary.LittleEndian.PutUint32(end[16:], 20)
	binary.LittleEndian.PutUint16(end[20:], 32)
	copy(end[22:], "fixture comment")
	if c.Mode == 5 {
		end[0] = 0
	}
	return append(archive, end...)
}

func main() {
	file, err := os.CreateTemp("", "go-lean-zip-reader-init-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Data = serialize(*c)
			fmt.Fprint(&input, bit(c.Strict), " ", c.Mode, " ", c.Prefix+20)
			for _, b := range c.Data {
				fmt.Fprint(&input, " ", b)
			}

			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-zip-reader-init", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d reader-init rows\n", label, len(rows))
	}
	profiles := [][]string{nil, {""}, {"./p", "a/../b"}, {"../bad"}, {"/absolute", "b"}, {"dir\\bad", "a.."}, {"\xff", "nul\x00"}}
	var fixed []fixture
	for mode := range 6 {
		for _, names := range profiles {
			for count := range 4 {
				for flags := range 8 {
					fixed = append(fixed, fixture{Mode: mode, Prefix: (flags & 1) * 43, Count: count, Strict: flags&2 != 0, Wide: flags&4 != 0, Names: names})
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
				names := profiles[rng.Intn(len(profiles))]
				prefix := 0
				if i%2 == 0 {
					prefix = rng.Intn(80)
				}
				rows[i] = fixture{Mode: rng.Intn(6), Prefix: prefix, Count: rng.Intn(4), Strict: rng.Intn(2) == 0, Wide: rng.Intn(3) == 0, Names: names}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIP_READER_INIT", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanZipReaderInit", "difftest/archive/zip/reader-init/testdata/init_test.go"))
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
