package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Version uint32
	Event   uint8
	Want    string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(version uint32, event uint8) {
		fmt.Fprintf(&input, "%d %d\n", version, event)
		cases = append(cases, testCase{Version: version, Event: event})
	}
	for version := range 64 {
		for event := range 256 {
			add(uint32(version), uint8(event))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			add(random.Uint32(), uint8(random.Uint32()))
		}
	}
	for i, got := range check.LeanRows("godiff-trace-event-name", len(cases), &input) {
		cases[i].Want = got
	}
	dir, err := os.MkdirTemp("", "golean-trace-event-name-")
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
	if err := os.Setenv("GOLEAN_EVENT_NAME_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/version/event-name/testdata/event_name_test.go"
	if err := check.TestInPackage("internal/trace/version", "TestGoLeanEventName", fixture); err != nil {
		return err
	}
	fmt.Printf("Matched %d trace event names\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
