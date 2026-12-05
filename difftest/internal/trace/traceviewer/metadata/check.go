package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	PID, TID, Focus                             uint64
	Priority, Task, Resource, FailAt, FailFlush int
	Name                                        []byte
	Want                                        string
}

func spec(tc testCase) string {
	pair := func(kind string, pid, tid uint64, rank int, name []byte) []string {
		fields := make([]string, len(name))
		for i, b := range name {
			fields[i] = strconv.Itoa(int(b))
		}
		return []string{
			fmt.Sprintf("%s_name:%d:%d:n:%s", kind, pid, tid, strings.Join(fields, ",")),
			fmt.Sprintf("%s_sort_index:%d:%d:s:%d", kind, pid, tid, rank),
		}
	}
	events := pair("process", 1, 0, 0, []byte("STATS"))
	if tc.Task != 0 {
		events = append(events, pair("process", 2, 0, 1, []byte("TASKS"))...)
		events = append(events, pair("thread", 2, tc.TID, tc.Priority, append([]byte("T"), tc.Name...))...)
	}
	events = append(events, pair("process", 0, 0, 2, tc.Name)...)
	for i, resource := range []struct {
		id   uint64
		name string
	}{{1000004, "GC"}, {1000002, "Network"}, {1000001, "Timers"}, {1000003, "Syscalls"}} {
		events = append(events, pair("thread", 0, resource.id, i-6, []byte(resource.name))...)
	}
	if tc.Resource != 0 {
		rank := int(tc.TID)
		if tc.Focus != 0 && tc.Focus == tc.TID {
			rank = -2
		}
		events = append(events, pair("thread", 0, tc.TID, rank, append([]byte("R"), tc.Name...))...)
	}
	flushed, failed := true, tc.FailFlush != 0
	if tc.FailAt > 0 && tc.FailAt <= len(events) {
		flushed, failed = false, true
		events = events[:tc.FailAt]
	}
	return fmt.Sprintf("%s|%s|%t:%t:%s", strings.Join(pair("process", tc.PID, 0, tc.Priority, tc.Name), ";"),
		strings.Join(pair("thread", tc.PID, tc.TID, tc.Priority, tc.Name), ";"), flushed, failed, strings.Join(events, ";"))
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d", strconv.IntSize, tc.PID, tc.TID, tc.Priority, tc.Focus,
			tc.Task, tc.Resource, tc.FailAt, tc.FailFlush)
		for _, b := range tc.Name {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	for task := range 2 {
		for resource := range 2 {
			for failure := range 20 {
				add(testCase{PID: 7, TID: math.MaxUint64, Priority: math.MinInt, Focus: math.MaxUint64,
					Task: task, Resource: resource, FailAt: failure, FailFlush: failure % 2, Name: []byte{0, 255}})
				add(testCase{Task: task, Resource: resource, FailAt: failure, FailFlush: failure % 2})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			tc := testCase{PID: random.Uint64(), TID: random.Uint64(), Priority: int(random.Uint64()),
				Task: random.IntN(2), Resource: random.IntN(2), FailAt: random.IntN(20), FailFlush: random.IntN(2),
				Name: []byte{byte(random.Uint32()), byte(random.Uint32())}}
			if i%2 == 0 {
				tc.Focus = tc.TID
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-metadata", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-metadata-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_METADATA_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/metadata/testdata/metadata_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanMetadata", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched all three metadata operations on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
