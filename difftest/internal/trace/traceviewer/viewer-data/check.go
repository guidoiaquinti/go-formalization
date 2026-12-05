package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type event struct {
	Name  string `json:"name,omitempty"`
	Phase string `json:"ph"`
	Time  int    `json:"ts"`
	PID   uint64 `json:"pid"`
	TID   uint64 `json:"tid"`
	Stack int    `json:"sf,omitempty"`
	End   int    `json:"esf,omitempty"`
}

type inputEvent struct {
	Event    event
	Required bool
}

type testCase struct {
	Start, Stop int64
	Unit        *string
	Events      []inputEvent
	Digest      [32]byte
}

func spec(tc testCase, encoded []string) string {
	var rows []string
	var names [4]bool
	for i, entry := range tc.Events {
		if !entry.Required && (int64(i) < tc.Start || int64(i) > tc.Stop) {
			continue
		}
		rows = append(rows, encoded[i]+"\n")
		for _, id := range []int{entry.Event.Stack, entry.Event.End} {
			if id > 0 && id < len(names) {
				names[id] = true
				if id == 2 {
					names[1] = true
				}
			}
		}
	}
	var out strings.Builder
	out.WriteByte('{')
	if tc.Unit != nil {
		value, err := json.Marshal(*tc.Unit)
		if err != nil {
			panic(err)
		}
		fmt.Fprintf(&out, "\"displayTimeUnit\":%s\n,", value)
	}
	if len(rows) > 0 {
		out.WriteString("\"traceEvents\": [")
		out.WriteString(strings.Join(rows, ","))
	}
	out.WriteString("], \"stackFrames\":{")
	var frames []string
	for i, f := range []string{`"1":{"name":"root"}`, `"2":{"name":"leaf","parent":1}`, `"3":{"name":"unused"}`} {
		if names[i+1] {
			frames = append(frames, f)
		}
	}
	out.WriteString(strings.Join(frames, ","))
	out.WriteString("}\n}")
	return out.String()
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		unitLength := -1
		var unit []byte
		if tc.Unit != nil {
			var err error
			unit, err = json.Marshal(*tc.Unit)
			if err != nil {
				panic(err)
			}
			unitLength = len(unit)
		}
		fmt.Fprintf(&input, "%d %d %d", tc.Start, tc.Stop, unitLength)
		for _, b := range unit {
			fmt.Fprintf(&input, " %d", b)
		}
		var encoded []string
		for _, entry := range tc.Events {
			data, err := json.Marshal(entry.Event)
			if err != nil {
				panic(err)
			}
			encoded = append(encoded, string(data))
			required := 0
			if entry.Required {
				required = 1
			}
			fmt.Fprintf(&input, " %d %d %d", required, entry.Event.Stack, entry.Event.End)
			for _, b := range data {
				fmt.Fprintf(&input, " %d", b)
			}
			fmt.Fprint(&input, " -1")
		}
		fmt.Fprintln(&input)
		tc.Digest = sha256.Sum256([]byte(spec(tc, encoded)))
		cases = append(cases, tc)
	}
	for _, bounds := range [][2]int64{{-2, -1}, {0, 0}, {1, 1}, {0, 2}, {2, 1}, {math.MinInt64, math.MaxInt64}} {
		for _, unit := range []*string{nil, new("ns"), new("µs\n")} {
			add(testCase{Start: bounds[0], Stop: bounds[1], Unit: unit})
			add(testCase{Start: bounds[0], Stop: bounds[1], Unit: unit, Events: []inputEvent{
				{Event: event{Name: "required", Phase: "M", Stack: 2}, Required: true},
				{Event: event{Name: "α", Phase: "I", Stack: 1, End: 4}},
				{Event: event{Name: "<&", Phase: "I", Stack: 3}},
			}})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{Start: int64(random.IntN(10) - 2), Stop: int64(random.IntN(10) - 2), Events: make([]inputEvent, random.IntN(7))}
			if random.IntN(3) != 0 {
				tc.Unit = new([]string{"ns", "µs", "\n<"}[random.IntN(3)])
			}
			for i := range tc.Events {
				tc.Events[i] = inputEvent{Event: event{Name: []string{"", "λ", "<x>", "x\ny"}[random.IntN(4)], Phase: "I",
					Time: random.IntN(1000) - 500, PID: random.Uint64(), TID: random.Uint64(), Stack: random.IntN(5), End: random.IntN(5)},
					Required: random.IntN(3) == 0}
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-viewer-data", len(cases), &input) {
		row, ok := strings.CutPrefix(got, "viewer|")
		// Use a record separator to preserve newlines without colliding with JSON string escapes.
		var encoded []string
		for _, entry := range cases[i].Events {
			data, err := json.Marshal(entry.Event)
			if err != nil {
				return err
			}
			encoded = append(encoded, string(data))
		}
		want := strings.ReplaceAll(spec(cases[i], encoded), "\n", "\x1e")
		if !ok || row != want {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, row, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-viewer-data-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_DATA_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/viewer-data/testdata/viewer_data_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanViewerData", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched trace viewer output on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
