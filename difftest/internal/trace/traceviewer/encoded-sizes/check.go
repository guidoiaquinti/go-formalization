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

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Size, Length, Parent int
	ID                   uint
	Name                 []byte
	Estimate             int
}

func estimate(id uint, name []byte, parent int) int {
	key := ""
	if id != 0 {
		key = strconv.FormatUint(uint64(id), 10)
	}
	suffix := ""
	if parent > 0 {
		suffix = fmt.Sprintf(",\"parent\":%d", parent)
	}
	return len(fmt.Sprintf("\"%s\":{\"name\":\"%s\"%s},", key, name, suffix))
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", strconv.IntSize, tc.Size, tc.Length, tc.ID, tc.Parent, len(tc.Name))
		tc.Estimate = estimate(tc.ID, tc.Name, tc.Parent)
		cases = append(cases, tc)
	}
	for _, size := range []int{math.MinInt, -1, 0, math.MaxInt} {
		for _, id := range []uint{0, 1, 9, 10, 99, 100, ^uint(0)} {
			for _, parent := range []int{math.MinInt, -1, 0, 1, 9, 10, math.MaxInt} {
				add(testCase{Size: size, ID: id, Parent: parent})
				add(testCase{Size: size, Length: 17, ID: id, Parent: parent, Name: []byte{'a', '"', '\\', 0, 255}})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			name := make([]byte, random.IntN(40))
			for i := range name {
				name[i] = byte(random.Uint32())
			}
			add(testCase{Size: int(random.Uint64()), Length: random.IntN(257), ID: uint(random.Uint64()),
				Parent: int(random.Uint64()), Name: name})
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-encoded-sizes", len(cases), &input) {
		tc := cases[i]
		if want := fmt.Sprintf("%d %d %d", tc.Size+tc.Length, tc.Length, tc.Estimate); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	dir, err := os.MkdirTemp("", "golean-traceviewer-encoded-sizes-")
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
	if err := os.Setenv("GOLEAN_TRACEVIEWER_SIZE_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/encoded-sizes/testdata/encoded_sizes_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanEncodedSizes", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched both splitter size helpers on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
