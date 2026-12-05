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
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Output                      int
	MinWidth, TabWidth, Padding int
	Pad                         byte
	Flags                       uint
}

func spec(tc testCase) string {
	if min(tc.MinWidth, tc.TabWidth, tc.Padding) < 0 {
		return "panic|panic"
	}
	flags := tc.Flags
	if tc.Pad == '\t' {
		flags &^= 1
	}
	pads := strings.TrimSuffix(strings.Repeat(fmt.Sprintf("%d,", tc.Pad), 8), ",")
	config := fmt.Sprintf("%d %d %d %d %s %d", tc.Output, tc.MinWidth, tc.TabWidth, tc.Padding, pads, flags)
	return config + " 0 4 0 0 0 false 0 1 3 true 0 5|" + config + " 0 0 0 0 0 false 0 1 0 false 0 0"
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", tc.Output, tc.MinWidth, tc.TabWidth, tc.Padding, tc.Pad, tc.Flags)
		cases = append(cases, tc)
	}
	for out := range 3 {
		for _, dims := range [][3]int{{0, 0, 0}, {-1, 0, 0}, {0, -1, 0}, {0, 0, -1}, {math.MaxInt, 1, 2}} {
			for _, pad := range []byte{0, '\t', ' ', 255} {
				for _, flags := range []uint{0, 1, ^uint(0)} {
					add(testCase{out, dims[0], dims[1], dims[2], pad, flags})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			pads := [...]byte{byte(random.Uint32()), '\t'}
			add(testCase{random.IntN(3), random.IntN(2048) - 100, random.IntN(32) - 2,
				random.IntN(32) - 2, pads[random.IntN(len(pads))], uint(random.Uint64())})
		}
	}
	for i, got := range check.LeanRows("godiff-tabwriter-init-writer", len(cases), &input) {
		if want := spec(cases[i]); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, cases[i], got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-tabwriter-init-writer-")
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
	if err := os.Setenv("GOLEAN_TABWRITER_INIT_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/text/tabwriter/init-writer/testdata/init_writer_test.go"
	if err := check.TestInPackage("text/tabwriter", "TestGoLeanInitWriter", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched Init and NewWriter on %d cases each\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
