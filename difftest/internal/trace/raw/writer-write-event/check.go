package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Event   byte
	Args    []uint64
	Data    []byte
	Matches int
	Failure int
	Code    int
	Writes  [][]byte
	Buffer  []byte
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
	profiles := []struct{ event, fixed, stack, data int }{{3, 2, 1, 0}, {5, 1, 0, 1}, {8, 1, 0, 0}}
	add := func(kind, matches, failure int, args []uint64, data []byte) {
		profile := profiles[kind]
		tc := testCase{byte(profile.event), args, data, matches, failure, 0, nil, nil}
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d", matches, profile.fixed, profile.stack, profile.data, profile.event, failure, len(args))
		for _, arg := range args {
			fmt.Fprintf(&input, " %d", arg)
		}
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		if matches == 0 {
			tc.Code, tc.Buffer = 3, []byte{254}
		} else {
			prefix := []byte{254, tc.Event}
			selected := args
			if profile.stack == 0 {
				selected = args[:profile.fixed]
			}
			for _, arg := range selected {
				prefix = binary.AppendUvarint(prefix, arg)
			}
			if profile.data == 1 {
				prefix = binary.AppendUvarint(prefix, uint64(len(data)))
			}
			tc.Writes = append(tc.Writes, prefix)
			if failure == 1 {
				tc.Code = 1
			} else if profile.data == 1 {
				tc.Writes = append(tc.Writes, data)
				tc.Code = failure
			}
		}
		cases = append(cases, tc)
	}
	for kind := range profiles {
		for matches := range 2 {
			for failure := range 3 {
				for _, size := range []int{0, 1, 127, 128} {
					add(kind, matches, failure, []uint64{0, 127, 128, ^uint64(0)}, make([]byte, size))
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			args := make([]uint64, 2+random.IntN(7))
			for i := range args {
				args[i] = random.Uint64() >> random.IntN(64)
			}
			data := make([]byte, random.IntN(20))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			add(random.IntN(len(profiles)), random.IntN(2), random.IntN(3), args, data)
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-writer-write-event", len(cases), &input) {
		tc := cases[i]
		writes := make([]string, len(tc.Writes))
		for j, data := range tc.Writes {
			writes[j] = render(data)
		}
		if want := fmt.Sprintf("%d|%s|%d|%s", tc.Code, render(tc.Buffer), len(writes), strings.Join(writes, ";")); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-writer-write-event-")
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
	if err := os.Setenv("GOLEAN_TRACE_WRITE_EVENT_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/writer-write-event/testdata/write_event_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanWriterWriteEvent", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched binary WriteEvent on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
