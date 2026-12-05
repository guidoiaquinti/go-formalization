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
	Kind          int
	Match, Failed bool
	Args          []uint64
	Data          []byte
	Text          string
}

func render(s string) string {
	fields := make([]string, len(s))
	for i := range len(s) {
		fields[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(fields, ",")
}

func flag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(kind int, match, failed bool, args []uint64, data []byte) {
		name := [...]string{"Stack", "String", "Frequency"}[kind]
		var text strings.Builder
		switch kind {
		case 0:
			fmt.Fprintf(&text, "%s id=%d nframes=%d", name, args[0], args[1])
			for i, value := range args[2:] {
				fmt.Fprintf(&text, "%s%s=%d", [...]string{"\n\t", " ", " ", " "}[i%4],
					[...]string{"pc", "func", "file", "line"}[i%4], value)
			}
		case 1:
			fmt.Fprintf(&text, "%s id=%d", name, args[0])
		default:
			fmt.Fprintf(&text, "%s freq=%d", name, args[0])
		}
		if data != nil {
			text.WriteString("\n\tdata=" + strconv.Quote(string(data)))
		}
		cases = append(cases, testCase{kind, match, failed, args, data, text.String()})
		fmt.Fprintf(&input, "%d %d %d %d %d", kind, flag(match), flag(failed), flag(data != nil), len(args))
		for _, arg := range args {
			fmt.Fprintf(&input, " %d", arg)
		}
		for _, b := range data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
	}
	for kind := range 3 {
		for _, match := range []bool{false, true} {
			for _, failed := range []bool{false, true} {
				for _, payload := range [][]byte{nil, {}, []byte("λ\n\xff=\""), []byte("猫\x00#")} {
					add(kind, match, failed, []uint64{0, ^uint64(0), 127, 128, 1, 2, 3}, payload)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			args := make([]uint64, 2+random.IntN(10))
			for i := range args {
				args[i] = random.Uint64() >> random.IntN(64)
			}
			var data []byte
			if random.IntN(3) != 0 {
				data = make([]byte, random.IntN(20))
				for i := range data {
					data[i] = byte(random.Uint32())
				}
			}
			add(random.IntN(3), random.IntN(2) != 0, random.IntN(2) != 0, args, data)
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-event-string", len(cases), &input) {
		tc := cases[i]
		code, written := 2, "-"
		if tc.Match {
			code, written = flag(tc.Failed), render(tc.Text+"\n")
		}
		if want := fmt.Sprintf("%s|%d|%s", render(tc.Text), code, written); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-event-string-")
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
	if err := os.Setenv("GOLEAN_TRACE_EVENT_STRING_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/event-string/testdata/event_string_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanEventStringAndTextWriter", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched Event.String and TextWriter.WriteEvent on %d cases each\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
