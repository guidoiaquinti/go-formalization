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
	Index, Start, Stop  int
	View, Flags         []byte
	Location            int
	WantRange, WantView []byte
	WantFlags           int
}

func render(data string) string {
	fields := make([]string, len(data))
	for i := range len(data) {
		fields[i] = strconv.Itoa(int(data[i]))
	}
	return strings.Join(fields, ",")
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d", tc.Index, tc.Start, tc.Stop, len(tc.View))
		for _, part := range [][]byte{tc.View, tc.Flags} {
			for _, b := range part {
				fmt.Fprintf(&input, " %d", b)
			}
		}
		fmt.Fprintln(&input)
		prefix := "/trace?view=" + string(tc.View)
		tc.WantRange = []byte(fmt.Sprintf("%s&start=%d&end=%d", prefix, tc.Start, tc.Stop))
		switch {
		case tc.Index < 0:
			tc.WantView = []byte(prefix)
		case tc.Index == 0:
			tc.WantView = tc.WantRange
		case tc.Index == 1:
			tc.WantView = []byte(fmt.Sprintf("%s&start=%d&end=%d", prefix, tc.Stop, tc.Start))
		}
		selected := "|" + string(tc.Flags) + "|"
		for i, flag := range []string{"stw", "background", "assist", "sweep", "perProc"} {
			if strings.Contains(selected, "|"+flag+"|") {
				tc.WantFlags |= 1 << i
			}
		}
		cases = append(cases, tc)
	}
	for i, flags := range []string{"", "stw", "|stw||stw|assist|", "perProc|sweep|background", " sweep|ASsist", "perProc%7Cstw", "\xff|stw"} {
		for _, index := range []int{math.MinInt, -1, 0, 1, 2, math.MaxInt} {
			for location := range 3 {
				add(testCase{Index: index, Start: math.MinInt, Stop: math.MaxInt, View: []byte{byte(i), 255, '?', '&'}, Flags: []byte(flags), Location: location})
			}
		}
	}
	words := []string{"", "stw", "background", "assist", "sweep", "perProc", "PERPROC", "unknown", "\x00", "assist "}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var flags []string
			for range random.IntN(10) {
				flags = append(flags, words[random.IntN(len(words))])
			}
			add(testCase{Index: random.IntN(7) - 2, Start: int(random.Uint64()), Stop: int(random.Uint64()),
				View: []byte{byte(random.Uint32()), byte(random.Uint32())}, Flags: []byte(strings.Join(flags, "|")), Location: random.IntN(3)})
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-view-options", len(cases), &input) {
		tc := cases[i]
		view := "-"
		if tc.Index < 2 {
			view = render(string(tc.WantView))
		}
		if want := fmt.Sprintf("%s|%s|%d", render(string(tc.WantRange)), view, tc.WantFlags); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-view-options-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_VIEW_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/view-options/testdata/view_options_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanViewOptions", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched URLs and utilization flags on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
