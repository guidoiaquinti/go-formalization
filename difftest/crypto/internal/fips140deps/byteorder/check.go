package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Word         uint64
	Offset, Size int
	Backing      []byte
	Want         string
}

func byteWire(b []byte) string {
	fields := make([]string, len(b))
	for i, v := range b {
		fields[i] = strconv.Itoa(int(v))
	}
	return strings.Join(fields, ",")
}

func expected(row fixture) string {
	var results []string
	start, end := row.Offset, row.Offset+row.Size
	for _, shape := range []struct {
		width  int
		little bool
	}{{2, true}, {4, false}, {8, false}, {8, true}} {
		if row.Size < shape.width {
			results = append(results, "bounds")
			continue
		}
		var value uint64
		for i, b := range row.Backing[start : start+shape.width] {
			shift := 8 * (shape.width - 1 - i)
			if shape.little {
				shift = 8 * i
			}
			value |= uint64(b) << shift
		}
		results = append(results, strconv.FormatUint(value, 10))
	}
	wordBytes := func(width int, little bool) []byte {
		result := make([]byte, width)
		for i := range result {
			shift := 8 * (width - 1 - i)
			if little {
				shift = 8 * i
			}
			result[i] = byte(row.Word >> shift)
		}
		return result
	}
	for _, shape := range []struct {
		width  int
		little bool
	}{{2, false}, {4, false}, {8, false}, {2, true}, {8, true}} {
		back := slices.Clone(row.Backing)
		ok := row.Size >= shape.width
		if ok {
			copy(back[start:start+shape.width], wordBytes(shape.width, shape.little))
		}
		results = append(results, fmt.Sprintf("%t:%s", ok, byteWire(back)))
	}
	for _, width := range []int{2, 4, 8} {
		back := slices.Clone(row.Backing)
		encoded := wordBytes(width, false)
		reused := len(back)-end >= width
		if reused {
			copy(back[end:end+width], encoded)
		}
		output := slices.Concat(row.Backing[start:end], encoded)
		results = append(results, fmt.Sprintf("%t:%s:%s", reused, byteWire(output), byteWire(back)))
	}
	return strings.Join(results, "|")
}

func main() {
	var rows []fixture
	for word := range 65536 {
		back := []byte{165, byte(word), byte(word >> 8), 0x81, 0xf3, 1, 2, 3, 4, 5, 6, 165}
		rows = append(rows, fixture{Word: 0x89abfedc32100000 | uint64(word), Offset: 1, Size: 8, Backing: back})
	}
	for offset := range 5 {
		for size := range 13 {
			for spare := range 10 {
				back := make([]byte, offset+size+spare)
				for i := range back {
					back[i] = byte(i + 165)
				}
				rows = append(rows, fixture{Word: 0x789abcdef0012345, Offset: offset, Size: size, Backing: back})
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			offset, size, spare := random.Intn(8), random.Intn(17), random.Intn(13)
			back := make([]byte, offset+size+spare)
			_, err := random.Read(back)
			must(err)
			rows = append(rows, fixture{Word: random.Uint64(), Offset: offset, Size: size, Backing: back})
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&input, r.Word, " ", r.Offset, " ", r.Size)
		for _, b := range r.Backing {
			fmt.Fprint(&input, " ", b)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-crypto-byteorder")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-crypto-fips140deps-byteorder", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FIPS_BYTEORDER", file.Name()))
	must(check.TestInPackage("crypto/internal/fips140deps/byteorder", "TestGoLeanByteOrder",
		"difftest/crypto/internal/fips140deps/byteorder/testdata/byteorder_test.go"))
	fmt.Printf("%d byte-order cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
