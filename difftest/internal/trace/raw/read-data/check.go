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
	Input   []byte
	Payload []byte
	Error   string
	Status  string
}

func spec(line string) testCase {
	tc := testCase{Input: []byte(line)}
	pos := strings.IndexByte(line, '=')
	if pos < 0 || strings.TrimSpace(line[:pos]) != "data" {
		tc.Status, tc.Error = "malformed", fmt.Sprintf("malformed data: %q", line)
		return tc
	}
	payload, err := strconv.Unquote(strings.TrimSpace(line[pos+1:]))
	if err != nil {
		tc.Status, tc.Error = "invalid", fmt.Sprintf("failed to parse data: %q: %v", line, err)
		return tc
	}
	tc.Status, tc.Payload = "ok", []byte(payload)
	return tc
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(line string) {
		fmt.Fprint(&input, "0")
		for i := range len(line) {
			fmt.Fprintf(&input, " %d", line[i])
		}
		fmt.Fprintln(&input)
		cases = append(cases, spec(line))
	}
	for _, line := range []string{"", "data", "data=", " data = \"\"", "data = 'λ'", "data = 'ab'", "data = \"=\"", "data=`a\rb\nc`", "data=\"\\xff\"", "data=\"\\uD800\"", "data=\"a\"#tail", "\u2007data\u3000= \"猫\"\u00a0", "Data=\"x\"", "data\x00=\"x\""} {
		add(line)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			part := make([]byte, random.IntN(24))
			for i := range part {
				part[i] = byte(random.Uint32())
			}
			value := strconv.Quote(string(part))
			switch random.IntN(5) {
			case 0:
				add("other=" + value)
			case 1:
				add("data=" + value + " #")
			case 2:
				add("data=" + value[:len(value)-1])
			default:
				add("\u2007data \t=\u00a0" + value + " \u3000")
			}
		}
	}
	for i, got := range check.LeanRows("godiff-trace-raw-read-data", len(cases), &input) {
		tc := cases[i]
		var want strings.Builder
		want.WriteString(tc.Status)
		for _, b := range tc.Payload {
			fmt.Fprintf(&want, ",%d", b)
		}
		if got != want.String() {
			return fmt.Errorf("case %d input %q: Lean returned %q, want %q", i, tc.Input, got, want.String())
		}
	}
	dir, err := os.MkdirTemp("", "golean-trace-read-data-")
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
	if err := os.Setenv("GOLEAN_TRACE_READ_DATA_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/raw/read-data/testdata/read_data_test.go"
	if err := check.TestInPackage("internal/trace/raw", "TestGoLeanReadData", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched text readData on %d cases\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
