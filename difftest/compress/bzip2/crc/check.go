package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Initial uint32
	Data    []byte
	Want    uint32
}

// updateBitwise computes the CRC one input bit at a time without a table.
func updateBitwise(initial uint32, data []byte) uint32 {
	crc := ^initial
	for _, b := range data {
		for shift := 7; shift >= 0; shift-- {
			feedback := uint32(b>>shift&1) ^ (crc >> 31)
			crc <<= 1
			if feedback != 0 {
				crc ^= 0x04c11db7
			}
		}
	}
	return ^crc
}

func run() error {
	var input bytes.Buffer
	fmt.Fprintln(&input, -1)
	var table [256]uint32
	fields := make([]string, len(table))
	for i := range table {
		table[i] = ^updateBitwise(^uint32(0), []byte{byte(i)})
		fields[i] = strconv.FormatUint(uint64(table[i]), 10)
	}
	var cases []testCase
	add := func(initial uint32, data []byte) {
		fmt.Fprint(&input, initial)
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{initial, data, updateBitwise(initial, data)})
	}
	for i := range 256 {
		add(0, []byte{byte(i)})
	}
	add(0, []byte("123456789"))
	add(0, nil)
	add(^uint32(0), nil)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := make([]byte, random.IntN(33))
			for j := range data {
				data[j] = byte(random.Uint32())
			}
			add(random.Uint32(), data)
		}
	}
	for i, got := range check.LeanRows("godiff-bzip2-crc", len(cases)+1, &input) {
		if i == 0 {
			if got != strings.Join(fields, ",") {
				return fmt.Errorf("Lean CRC table does not match the bitwise oracle")
			}
			continue
		}
		tc := cases[i-1]
		if got != strconv.FormatUint(uint64(tc.Want), 10) {
			return fmt.Errorf("case %d %+v: Lean returned %q", i-1, tc, got)
		}
	}
	file, err := os.CreateTemp("", "golean-bzip2-crc-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(struct {
		Table [256]uint32
		Cases []testCase
	}{table, cases})
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_BZIP2_CRC_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/compress/bzip2/crc/testdata/crc_test.go"
	if err := check.TestInPackage("compress/bzip2", "TestGoLeanCRC", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched all %d table entries and %d CRC updates\n", len(table), len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
