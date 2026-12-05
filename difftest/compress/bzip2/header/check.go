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
	Data  []byte
	Magic bool
	Table int
	Want  string
}

func spec(tc testCase) string {
	pos, err, eof := 0, "ok", false
	crc, size, table := 42, 7, tc.Table
	read := func(width int) int {
		if len(tc.Data)-pos < width {
			pos = len(tc.Data)
			eof = true
			return 0
		}
		var value int
		for range width {
			value = value<<8 | int(tc.Data[pos])
			pos++
		}
		return value
	}
	if tc.Magic && read(2) != 0x425a {
		err = "bad magic value"
	} else if read(1) != 'h' {
		err = "non-Huffman entropy encoding"
	} else if level := read(1); level < '1' || level > '9' {
		err = "invalid compression level"
	} else {
		crc, size = 0, 100000*(level-'0')
		table = max(table, size)
	}
	msg := []byte("bzip2 data invalid: " + string(tc.Data))
	fields := make([]string, len(msg))
	for i, b := range msg {
		fields[i] = strconv.Itoa(int(b))
	}
	return fmt.Sprintf("%d|0|0|%s|%d|%d|%d|%d|%t|%s", len(tc.Data), err, crc, size, table, len(tc.Data)-pos, eof, strings.Join(fields, ","))
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		magic := 0
		if tc.Magic {
			magic = 1
		}
		fmt.Fprintf(&input, "%d %d", magic, tc.Table)
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	for _, magic := range []bool{false, true} {
		for _, table := range []int{0, 900000} {
			for level := byte('0'); level <= ':'; level++ {
				data := []byte{'h', level, 0xff}
				if magic {
					data = append([]byte("BZ"), data...)
				}
				add(testCase{Data: data, Magic: magic, Table: table})
			}
		}
	}
	for _, data := range []string{"", "B", "BZ", "BZh"} {
		add(testCase{Data: []byte(data), Magic: true})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := []byte{'B', 'Z', 'h', byte('1' + random.IntN(10)), byte(random.Uint32())}
			if random.IntN(2) == 0 {
				data[random.IntN(len(data))] = byte(random.Uint32())
			}
			magic := random.IntN(2) == 0
			if !magic {
				data = data[2:]
			}
			data = data[:random.IntN(len(data)+1)]
			add(testCase{Data: data, Magic: magic, Table: 900000})
		}
	}
	for i, got := range check.LeanRows("godiff-bzip2-header", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	file, err := os.CreateTemp("", "golean-bzip2-header-*.json")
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
	if err := os.Setenv("GOLEAN_BZIP2_HEADER_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/compress/bzip2/header/testdata/header_test.go"
	if err := check.TestInPackage("compress/bzip2", "TestGoLeanHeader", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched bzip2 reader construction, structural errors, and setup on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
