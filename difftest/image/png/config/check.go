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
	Stage, CB, Depth, Signature int
	Data                        []byte
	Want                        string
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
		fmt.Fprintf(&input, "%d %d %d %d %d", strconv.IntSize, tc.Stage, tc.CB, tc.Depth, tc.Signature)
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for stage := range 6 {
		for _, tag := range []string{"IHDR", "PLTE", "tRNS", "IDAT", "IEND", "tEXt"} {
			add(testCase{Stage: stage, CB: 10, Depth: 8, Signature: 1, Data: chunk(tag, nil)})
		}
	}
	add(testCase{Signature: 1, Data: []byte{128, 0, 0, 0, 't', 'E', 'X', 't'}})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			col := []byte{0, 2, 3, 4, 6}[random.IntN(5)]
			depth := byte(8)
			if col != 3 && random.IntN(2) == 0 {
				depth = 16
			}
			ihdr := chunk("IHDR", []byte{0, 0, 0, byte(1 + random.IntN(8)), 0, 0, 0, byte(1 + random.IntN(8)), depth, col, 0, 0, byte(random.IntN(2))})
			plte := chunk("PLTE", []byte{9, 8, 7, 6, 5, 4})
			trns := chunk("tRNS", []byte{128, 255, 1})
			idat := chunk("IDAT", []byte{1, 2, 3})
			iend := chunk("IEND", nil)
			extra := chunk("tEXt", []byte{byte(random.Uint32()), 0, 42})
			data := ihdr
			switch random.IntN(7) {
			case 0:
				data = append(data, plte...)
				data = append(data, trns...)
			case 1:
				data = append(data, plte...)
				data = append(data, idat...)
			case 2:
				data = append(data, idat...)
			case 3:
				data = append(data, iend...)
			case 4:
				data = append(extra, data...)
			case 5:
				data = [][]byte{plte, trns, idat, iend, extra}[random.IntN(5)]
			}
			if random.IntN(4) == 0 {
				data = data[:random.IntN(len(data)+1)]
			}
			if len(data) > 0 && random.IntN(5) == 0 {
				data[len(data)-1] ^= 1
			}
			add(testCase{Stage: random.IntN(6), CB: random.IntN(16), Depth: 8, Signature: random.IntN(2), Data: data})
		}
	}
	for i, got := range check.LeanRows("godiff-png-config", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-png-config-*.json")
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
	if err := os.Setenv("GOLEAN_PNG_CONFIG_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/image/png/config/testdata/config_test.go"
	if err := check.TestInPackage("image/png", "TestGoLeanPNGConfig", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched PNG chunk dispatch and configuration decoding on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
