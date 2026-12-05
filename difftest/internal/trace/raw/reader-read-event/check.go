package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Input, Payload, Rest []byte
	Args                 []uint64
	Kind                 byte
	Status               string
}

func spec(input []byte) (tc testCase) {
	tc.Input = input
	r := bytes.NewReader(input)
	defer func() {
		tc.Rest = input[len(input)-r.Len():]
		if tc.Status != "ok" {
			tc.Kind, tc.Args, tc.Payload = 0, nil, nil
		}
	}()
	read := func() (uint64, bool) {
		value, err := binary.ReadUvarint(r)
		switch err {
		case nil:
			return value, true
		case io.EOF:
			tc.Status = "eof"
		case io.ErrUnexpectedEOF:
			tc.Status = "truncated"
		default:
			tc.Status = "overflow"
		}
		return 0, false
	}
	kind, err := r.ReadByte()
	if err != nil {
		tc.Status = "eof"
		return tc
	}
	tc.Kind = kind
	switch kind {
	case 3, 5, 8:
	default:
		tc.Status = "invalid"
		return tc
	}
	first, ok := read()
	if !ok {
		return tc
	}
	tc.Args = []uint64{first}
	switch kind {
	case 3:
		frames, ok := read()
		if !ok {
			return tc
		}
		tc.Args = append(tc.Args, frames)
		for range int(frames) {
			for range 4 {
				arg, ok := read()
				if !ok {
					return tc
				}
				tc.Args = append(tc.Args, arg)
			}
		}
	case 5:
		length, ok := read()
		if !ok {
			return tc
		}
		size := max(0, int(length))
		if size > r.Len() {
			r.Seek(0, io.SeekEnd)
			tc.Status = "eof"
			return tc
		}
		if size > 0 {
			tc.Payload = make([]byte, size)
			_, _ = io.ReadFull(r, tc.Payload)
		}
	}
	tc.Status = "ok"
	return tc
}

func render(data []byte) string {
	fields := make([]string, len(data))
	for i, b := range data {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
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
		cases = append(cases, spec(data))
	}
	for _, data := range [][]byte{nil, {0, 7}, {255, 7}, {3}, {3, 0, 0, 7}, {3, 0, 1, 1, 2, 3, 4, 7}, {3, 0, 1, 1, 2}, {5, 7}, {5, 7, 0, 9}, {5, 7, 1, 8, 9}, {5, 7, 2, 8}, {8, 128}, append([]byte{8}, bytes.Repeat([]byte{128}, 11)...)} {
		add(data)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			kind := [...]byte{0, 3, 5, 8, 255}[random.IntN(5)]
			data := binary.AppendUvarint([]byte{kind}, random.Uint64())
			switch kind {
			case 3:
				frames := random.IntN(4)
				data = binary.AppendUvarint(data, uint64(frames))
				for range frames * 4 {
					data = binary.AppendUvarint(data, random.Uint64()>>random.IntN(64))
				}
			case 5:
				size := random.IntN(17)
				data = binary.AppendUvarint(data, uint64(size))
				for range size {
					data = append(data, byte(random.Uint32()))
				}
			}
			if random.IntN(3) == 0 {
				data = data[:random.IntN(len(data))]
			} else {
				data = append(data, 0xa5)
			}
			add(data)
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-reader-read-event", len(cases), &input) {
		tc := cases[i]
		outcome := tc.Status
		if tc.Status == "ok" {
			fields := make([]string, len(tc.Args))
			for j, arg := range tc.Args {
				fields[j] = strconv.FormatUint(arg, 10)
			}
			outcome = fmt.Sprintf("ok:26:%d:%s:%s", tc.Kind, strings.Join(fields, ","), render(tc.Payload))
		}
		if want := outcome + "|" + render(tc.Rest); got != want {
			return fmt.Errorf("case %d input %x: Lean returned %q, want %q", i, tc.Input, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-reader-read-event-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "cases.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TRACE_BINARY_EVENT_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/reader-read-event/testdata/read_event_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanReaderReadEvent", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched binary ReadEvent on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
