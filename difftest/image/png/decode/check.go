package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/adler32"
	"hash/crc32"
	"log"
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Data []byte
	Want string
}

var signature = []byte{137, 80, 78, 71, 13, 10, 26, 10}

func chunk(tag string, payload []byte) []byte {
	result := binary.BigEndian.AppendUint32(nil, uint32(len(payload)))
	result = append(result, tag...)
	result = append(result, payload...)
	return binary.BigEndian.AppendUint32(result, crc32.ChecksumIEEE(result[4:]))
}

func stored(data []byte, bad bool) []byte {
	z := []byte{0x78, 0x01, 0x01}
	z = binary.LittleEndian.AppendUint16(z, uint16(len(data)))
	z = binary.LittleEndian.AppendUint16(z, ^uint16(len(data)))
	z = append(z, data...)
	checksum := adler32.Checksum(data)
	if bad {
		checksum ^= 1
	}
	return binary.BigEndian.AppendUint32(z, checksum)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(data []byte) {
		fmt.Fprint(&input, strconv.IntSize)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{Data: data})
	}
	adam7 := [][4]int{{8, 8, 0, 0}, {8, 8, 4, 0}, {4, 8, 0, 4}, {4, 4, 2, 0}, {2, 4, 0, 2}, {2, 2, 1, 0}, {1, 2, 0, 1}}
	build := func(w, h, mode, interlaced, variant int, random *rand.Rand) []byte {
		depth, color, channels := byte(8), byte(0), 1
		switch mode {
		case 1:
			color, channels = 2, 3
		case 2:
			color = 3
		case 3:
			color, channels = 6, 4
		case 4:
			depth, color, channels = 16, 0, 2
		}
		data := append(bytes.Clone(signature), chunk("IHDR", []byte{0, 0, 0, byte(w), 0, 0, 0, byte(h), depth, color, 0, 0, byte(interlaced)})...)
		if mode == 2 {
			data = append(data, chunk("PLTE", []byte{1, 2, 3, 4, 5, 6})...)
		}
		var rows []byte
		passes := [][4]int{{1, 1, 0, 0}}
		if interlaced == 1 {
			passes = adam7
		}
		for _, p := range passes {
			pw, ph := (w+p[0]-1-p[2])/p[0], (h+p[1]-1-p[3])/p[1]
			if pw == 0 || ph == 0 {
				continue
			}
			for range ph {
				rows = append(rows, byte(random.IntN(5)))
				for range pw * channels {
					rows = append(rows, byte(random.Uint32()))
				}
			}
		}
		switch variant {
		case 1:
			rows = rows[:len(rows)-1]
		case 2:
			rows = append(rows, 42)
		case 3:
			rows[0] = 5
		}
		z := stored(rows, variant == 4)
		if variant == 5 {
			z[0] = 0
		}
		if variant == 6 {
			data = append(data, chunk("IDAT", z[:len(z)/2])...)
			z = z[len(z)/2:]
		}
		data = append(data, chunk("IDAT", z)...)
		if variant == 7 {
			data[len(data)-1] ^= 1
		}
		if variant != 8 {
			data = append(data, chunk("IEND", nil)...)
		}
		return data
	}
	add(nil)
	add(signature)
	add(append(bytes.Clone(signature), chunk("IEND", nil)...))
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(build(1+random.IntN(6), 1+random.IntN(6), random.IntN(5), random.IntN(2), random.IntN(9), random))
		}
	}
	for i, got := range check.LeanRows("godiff-png-decode", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-png-decode-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_PNG_DECODE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/png/decode/testdata/decode_test.go"
	if err := check.TestInPackage("image/png", "TestGoLeanPNGDecode", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched PNG decode integration on %d streams\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
