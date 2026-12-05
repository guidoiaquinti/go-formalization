package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Path  string
	Asset string
}

func run() error {
	cases := []testCase{
		{"/static/trace_viewer_full.html", "trace"},
		{"/static/webcomponents.min.js", "components"},
		{"/trace_viewer_full.html", "missing"},
		{"/webcomponents.min.js", "missing"},
		{"/static/Trace_viewer_full.html", "missing"},
		{"/static/webcomponents.min.JS", "missing"},
	}
	for i := range 256 {
		cases = append(cases, testCase{fmt.Sprintf("/static/asset-%02x.js", i), "missing"})
	}
	var input bytes.Buffer
	for _, tc := range cases {
		fmt.Fprintln(&input, tc.Path)
	}
	for i, got := range check.LeanRows("godiff-traceviewer-static", len(cases), &input) {
		if got != cases[i].Asset {
			return fmt.Errorf("%s: Lean returned %q, want %q", cases[i].Path, got, cases[i].Asset)
		}
	}
	file, err := os.CreateTemp("", "golean-traceviewer-static-*.json")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_STATIC_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/static/testdata/static_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanStatic", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched embedded asset selection on %d paths\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
