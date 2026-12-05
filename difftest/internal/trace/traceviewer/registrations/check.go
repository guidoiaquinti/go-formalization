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
	ID, Old                       uint64
	Rule, Resources, Tasks, Index int
	Name                          []byte
}

func render(data []byte) string {
	fields := make([]string, len(data))
	for i, b := range data {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func spec(tc testCase) string {
	resource, oldResource, task, oldTask := "-", "-", "-", "-"
	if tc.Resources != 0 {
		oldResource = "1"
		if tc.ID == tc.Old {
			resource = oldResource
		}
	}
	if tc.Tasks != 0 {
		oldTask = "2:7"
		if tc.ID == tc.Old {
			task = oldTask
		}
	}
	rCode, tCode := 0, 0
	name := render(tc.Name)
	switch {
	case tc.Rule == 3:
		rCode = 1
	case tc.Rule == 2:
	case tc.Resources == 0:
		rCode = 2
	default:
		resource = name
		if tc.ID == tc.Old {
			oldResource = name
		}
	}
	if tc.Tasks == 0 {
		tCode = 2
	} else {
		task = fmt.Sprintf("%s:%d", name, tc.Index)
		if tc.ID == tc.Old {
			oldTask = task
		}
	}
	return fmt.Sprintf("%s|%d|%t|%s|%s|%d|%s|%s", name, rCode, tc.Rule != 0,
		resource, oldResource, tCode, task, oldTask)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d", tc.ID, tc.Old, tc.Rule, tc.Resources, tc.Tasks, tc.Index)
		for _, b := range tc.Name {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for rule := range 4 {
		for resources := range 2 {
			for tasks := range 2 {
				add(testCase{0, 0, rule, resources, tasks, math.MinInt, nil})
				add(testCase{math.MaxUint64, 0, rule, resources, tasks, math.MaxInt, []byte{0, 255}})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			id, old := random.Uint64(), random.Uint64()
			if random.IntN(2) == 0 {
				old = id
			}
			name := make([]byte, random.IntN(17))
			for i := range name {
				name[i] = byte(random.Uint32())
			}
			add(testCase{id, old, random.IntN(4), random.IntN(2), random.IntN(2), int(random.Uint64()), name})
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-registrations", len(cases), &input) {
		if want := spec(cases[i]); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, cases[i], got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-registrations-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_REGISTRATIONS", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/registrations/testdata/registrations_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanRegistrations", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched four registration operations on %d cases each\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
