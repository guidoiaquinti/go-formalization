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
	Present bool
	Name    string
	Archive []byte
	Want    string
}

func put16(dst []byte, x int) { binary.LittleEndian.PutUint16(dst, uint16(x)) }
func put32(dst []byte, x int) { binary.LittleEndian.PutUint32(dst, uint32(x)) }

func archive(name string, data []byte, localExtra, centralExtra, comment, mode int) []byte {
	var file, directory []byte
	var localAt, centralAt int
	for i, label := range []string{"first", name} {
		at := len(file)
		payload := data
		if i == 0 && name == "first" {
			payload = []byte("first duplicate")
		}
		local := make([]byte, 30)
		put32(local, 0x04034b50)
		put16(local[26:], len(label))
		put16(local[28:], localExtra)
		file = append(file, local...)
		file = append(file, label...)
		file = append(file, make([]byte, localExtra)...)
		file = append(file, payload...)
		central := make([]byte, 46)
		put32(central, 0x02014b50)
		put32(central[24:], len(payload))
		put16(central[28:], len(label))
		put16(central[30:], centralExtra)
		put16(central[32:], comment)
		put32(central[42:], at)
		if i == 1 {
			localAt, centralAt = at, len(directory)
		}
		directory = append(directory, central...)
		directory = append(directory, label...)
		directory = append(directory, make([]byte, centralExtra+comment)...)
	}
	end := make([]byte, 22)
	put32(end, 0x06054b50)
	put16(end[10:], 2)
	put32(end[12:], len(directory))
	put32(end[16:], len(file))
	switch mode {
	case 1:
		end[0] = 0
	case 2:
		put32(end[16:], 2000)
	case 3:
		put32(end[12:], 2000)
	case 4:
		directory[centralAt] = 0
	case 5:
		put16(directory[centralAt+10:], 8)
	case 6:
		put32(directory[centralAt+42:], 2000)
	case 7:
		file[localAt] = 0
	case 8:
		put16(file[localAt+8:], 8)
	case 9:
		put16(file[localAt+26:], len(name)+1)
	case 10:
		if name != "" {
			file[localAt+30] ^= 1
		}
	case 11:
		put16(file[localAt+28:], 2000)
	case 12:
		put32(directory[centralAt+24:], 2000)
	case 13:
		put16(end[10:], 1)
	case 14:
		put32(end[12:], 0)
		put32(end[16:], 2000)
	case 15:
		put16(directory[centralAt+10:], 99)
		file[localAt] = 0
	case 16:
		return end[:21]
	}
	return append(append(file, directory...), end...)
}

func main() {
	f, err := os.CreateTemp("", "golean-time-zone-zip-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			present := 0
			if c.Present {
				present = 1
			}
			fmt.Fprint(&input, present, " ", len(c.Name))
			for _, value := range []byte(c.Name) {
				fmt.Fprint(&input, " ", value)
			}
			for _, value := range c.Archive {
				fmt.Fprint(&input, " ", value)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-zone-zip", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	var fixed []fixture
	for mode := range 17 {
		for _, name := range []string{"", "Zone", "G/\xff", "first"} {
			for _, data := range [][]byte{nil, {0, 255, 5}} {
				a := archive(name, data, 2, 3, 4, mode)
				for _, query := range []string{name, "first", "not found"} {
					fixed = append(fixed, fixture{true, query, a, ""})
				}
			}
		}
	}
	fixed = append(fixed, fixture{Name: "Zone"}, fixture{Present: true, Name: "Zone"})
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rawName := make([]byte, rng.Intn(14))
				rng.Read(rawName)
				name := string(rawName)
				d := make([]byte, rng.Intn(23))
				rng.Read(d)
				query := name
				if i%3 == 0 {
					query = "first"
				} else if i%3 == 1 {
					query = "missing"
				}
				a := archive(name, d, rng.Intn(5), rng.Intn(5), rng.Intn(7), rng.Intn(17))
				rows[i] = fixture{Present: rng.Intn(15) != 0, Name: query, Archive: a}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_ZIP", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanTimeZoneZip", "difftest/time/zone-zip/testdata/export_test.go",
		"difftest/time/zone-zip/testdata/zip_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
