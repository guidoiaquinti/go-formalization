package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Data           []byte
	Mode, Capacity int
	Want           string
}

func spec(tc testCase) string {
	pos := 0
	setup, eof := tc.Mode == 1, tc.Mode == 2
	n, crc := 0, uint32(0)
	err := "ok"
	readHeader := func(magic bool) string {
		if magic {
			pos = min(len(tc.Data), 2)
			if pos < 2 {
				return "unexpected EOF"
			}
			if string(tc.Data[:2]) != "BZ" {
				return "bad magic value"
			}
		}
		if len(tc.Data)-pos == 0 {
			return "unexpected EOF"
		}
		encoding := tc.Data[pos]
		pos++
		if encoding != 'h' {
			return "non-Huffman entropy encoding"
		}
		if len(tc.Data)-pos == 0 {
			return "unexpected EOF"
		}
		level := tc.Data[pos]
		pos++
		if level < '1' || level > '9' {
			return "invalid compression level"
		}
		return "ok"
	}
	switch tc.Mode {
	case 2:
		err = "EOF"
	case 3:
		if tc.Capacity > 0 {
			n, crc = 1, 0x81b02d8b
		}
	case 4:
		if tc.Capacity > 0 {
			err = "block checksum mismatch"
		}
	default:
		if !setup {
			err = readHeader(true)
			setup = err == "ok"
		}
		for err == "ok" && tc.Capacity != 0 {
			if len(tc.Data)-pos < 6 {
				pos = len(tc.Data)
				err = "unexpected EOF"
				if tc.Mode == 1 {
					err = "bad magic value found"
				}
				break
			}
			marker := tc.Data[pos : pos+6]
			pos += 6
			if !bytes.Equal(marker, []byte{0x17, 0x72, 0x45, 0x38, 0x50, 0x90}) {
				err = "bad magic value found"
				break
			}
			if len(tc.Data)-pos < 4 {
				pos = len(tc.Data)
				err = "unexpected EOF"
				break
			}
			checksum := tc.Data[pos : pos+4]
			pos += 4
			if !bytes.Equal(checksum, []byte{0, 0, 0, 0}) {
				err = "file checksum mismatch"
				break
			}
			if len(tc.Data)-pos == 0 {
				err, eof = "EOF", true
				break
			}
			if len(tc.Data)-pos == 1 {
				pos++
				err = "unexpected EOF"
				break
			}
			pair := string(tc.Data[pos : pos+2])
			pos += 2
			if pair != "BZ" {
				err = "bad magic value in continuation file"
				break
			}
			before := pos
			err = readHeader(false)
			if err == "unexpected EOF" && tc.Mode == 1 {
				err = "non-Huffman entropy encoding"
				if pos > before {
					err = "invalid compression level"
				}
			}
		}
	}
	return fmt.Sprintf("%d|%s|%t|%t|%d|%d", n, err, setup, eof, len(tc.Data)-pos, crc)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d", tc.Mode, tc.Capacity)
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	end := []byte{0x17, 0x72, 0x45, 0x38, 0x50, 0x90, 0, 0, 0, 0}
	stream := append([]byte("BZh1"), end...)
	combined := append(bytes.Clone(stream), stream...)
	for mode := range 5 {
		for _, size := range []int{0, 1, 6} {
			add(testCase{Mode: mode, Capacity: size})
		}
	}
	for i := 0; i <= len(combined); i++ {
		add(testCase{Data: combined[:i], Capacity: 1})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			mode := random.IntN(2)
			data := bytes.Clone(combined)
			if mode == 1 {
				data = data[4:]
			}
			if random.IntN(2) == 0 {
				data[random.IntN(len(data))] ^= 0x80
			}
			data = data[:random.IntN(len(data)+1)]
			add(testCase{Data: data, Mode: mode, Capacity: random.IntN(3)})
		}
	}
	for i, got := range check.LeanRows("godiff-bzip2-read-flow", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	file, err := os.CreateTemp("", "golean-bzip2-read-flow-*.json")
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
	if err := os.Setenv("GOLEAN_BZIP2_READ_FLOW_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/compress/bzip2/read-flow/testdata/read_flow_test.go"
	if err := check.TestInPackage("compress/bzip2", "TestGoLeanReadFlow", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched bzip2 reader flow on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
