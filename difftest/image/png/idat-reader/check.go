package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"log"
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Data      []byte
	Remaining uint32
	Requests  []int
	Want      string
}

func chunk(tag string, payload []byte) []byte {
	result := binary.BigEndian.AppendUint32(nil, uint32(len(payload)))
	result = append(result, tag...)
	result = append(result, payload...)
	return binary.BigEndian.AppendUint32(result, crc32.ChecksumIEEE(result[4:]))
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d", strconv.IntSize, tc.Remaining, len(tc.Data))
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		for _, n := range tc.Requests {
			fmt.Fprintf(&input, " %d", n)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	full := append(chunk("IDAT", []byte{1, 2})[8:], chunk("IDAT", nil)...)
	full = append(full, chunk("IDAT", []byte{3, 4, 5})...)
	full = append(full, chunk("IEND", nil)...)
	for length := 0; length <= len(full); length++ {
		add(testCase{Data: full[:length], Remaining: 2, Requests: []int{0, 1, 1, 4, 1, 1}})
	}
	add(testCase{Remaining: 0x80000000, Data: []byte{1, 2, 3}, Requests: []int{1, 2, 4, 0}})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			randomPayload := func() []byte {
				p := make([]byte, random.IntN(10))
				for i := range p {
					p[i] = byte(random.Uint32())
				}
				return p
			}
			first := randomPayload()
			data := chunk("IDAT", first)[8:]
			for range random.IntN(4) {
				data = append(data, chunk("IDAT", randomPayload())...)
			}
			data = append(data, chunk("IEND", nil)...)
			if random.IntN(3) == 0 {
				data = data[:random.IntN(len(data)+1)]
			}
			if len(data) > 0 && random.IntN(5) == 0 {
				data[random.IntN(len(data))] ^= 1
			}
			requests := make([]int, 1+random.IntN(8))
			for i := range requests {
				requests[i] = random.IntN(16)
			}
			add(testCase{Data: data, Remaining: uint32(len(first)), Requests: requests})
		}
	}
	for i, got := range check.LeanRows("godiff-png-idat-reader", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-png-idat-reader-*.json")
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
	if err := os.Setenv("GOLEAN_PNG_IDAT_READER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/png/idat-reader/testdata/idat_reader_test.go"
	if err := check.TestInPackage("image/png", "TestGoLeanPNGIDATReader", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched PNG IDAT stream reading on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
