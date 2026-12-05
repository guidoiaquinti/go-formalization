package main

import (
	"bytes"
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
	Input      string
	Failed     bool
	Code, Kind int
	Args       []uint64
	Data       []byte
	Remaining  int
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
	add := func(lines []string, failed bool, code, kind int, args []uint64, data []byte, remaining int) {
		flag := 0
		if failed {
			flag = 1
		}
		fmt.Fprintf(&input, "%d %d", strconv.IntSize, flag)
		var source strings.Builder
		for _, line := range lines {
			source.WriteString(line + "\r\n")
			for i := range len(line) {
				fmt.Fprintf(&input, " %d", line[i])
			}
			fmt.Fprint(&input, " -1")
		}
		fmt.Fprintln(&input)
		cases = append(cases, testCase{source.String(), failed, code, kind, args, data, remaining})
	}
	add(nil, false, 1, 0, nil, nil, 0)
	add([]string{"# comment", "\u2007"}, true, 2, 0, nil, nil, 0)
	add([]string{"Stack id=0 nframes=0"}, false, 0, 3, []uint64{0, 0}, nil, 0)
	add([]string{"String id=0", "data=\"\""}, false, 0, 5, []uint64{0}, []byte{}, 0)
	add([]string{"Stack id=0 nframes=2", "pc=1 func=2 file=3 line=4"}, false, 5, 0, nil, nil, 0)
	add([]string{"String id=0", "data=\"\\xff\""}, false, 0, 5, []uint64{0}, []byte{255}, 0)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			id := random.Uint64()
			lines := []string{"", "\u2007# prefix"}
			frequency := fmt.Sprintf("Frequency freq=%d", id)
			stack := fmt.Sprintf("Stack id=%d nframes=1", id)
			text := fmt.Sprintf("String id=%d", id)
			switch random.IntN(11) {
			case 0:
				add(append(lines, frequency, "tail"), false, 0, 8, []uint64{id}, nil, 1)
			case 1:
				frame := fmt.Sprintf("pc=%d func=3 file=4 line=5", id)
				add(append(lines, stack, "# frame", frame, "tail"), false, 0, 3, []uint64{id, 1, id, 3, 4, 5}, nil, 1)
			case 2:
				data := []byte{byte(id), byte(id >> 8)}
				add(append(lines, text, "", "data = "+strconv.Quote(string(data)), "tail"), false, 0, 5, []uint64{id}, data, 1)
			case 3:
				add(append(lines, "Missing", "tail"), false, 3, 0, nil, nil, 1)
			case 4:
				add(append(lines, frequency+" extra", "tail"), false, 4, 0, nil, nil, 1)
			case 5:
				add(append(lines, stack, "# no frame"), false, 5, 0, nil, nil, 0)
			case 6:
				add(append(lines, stack, "pc=0 func=1 wrong=2 line=3", "tail"), false, 6, 0, nil, nil, 1)
			case 7:
				add(append(lines, text, "# no payload"), false, 7, 0, nil, nil, 0)
			case 8:
				add(append(lines, text, "data=bad", "tail"), false, 8, 0, nil, nil, 1)
			case 9:
				add(append(lines, text), true, 2, 0, nil, nil, 0)
			case 10:
				add(append(lines, stack), true, 2, 0, nil, nil, 0)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-text-reader-read-event", len(cases), &input) {
		tc := cases[i]
		outcome := fmt.Sprintf("error:%d", tc.Code)
		if tc.Code == 0 {
			args := make([]string, len(tc.Args))
			for j, arg := range tc.Args {
				args[j] = strconv.FormatUint(arg, 10)
			}
			data := "-"
			if tc.Data != nil {
				data = render(tc.Data)
			}
			outcome = fmt.Sprintf("ok:26:%d:%s:%s", tc.Kind, strings.Join(args, ","), data)
		}
		if want := fmt.Sprintf("%s|%d", outcome, tc.Remaining); got != want {
			return fmt.Errorf("case %d input %q: Lean returned %q, want %q", i, tc.Input, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-text-reader-read-event-")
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
	if err := os.Setenv("GOLEAN_TRACE_TEXT_EVENT_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/text-reader-read-event/testdata/read_event_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanTextReaderReadEvent", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched text ReadEvent on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
