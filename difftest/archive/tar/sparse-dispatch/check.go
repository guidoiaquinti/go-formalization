package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type extent struct{ Offset, Length int64 }
type testCase struct {
	Mode    int
	Size    int64
	Entries []extent
	Want    string
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d %d", tc.Mode, tc.Size)
		for _, e := range tc.Entries {
			fmt.Fprintf(&input, " %d %d", e.Offset, e.Length)
		}
		fmt.Fprintln(&input)
		cases = append(cases, tc)
	}
	for mode := range 9 {
		add(testCase{Mode: mode, Size: 9})
		add(testCase{Mode: mode, Size: 9, Entries: []extent{{0, 1}, {4, 0}, {6, 2}}})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			tc := testCase{Mode: random.IntN(9), Size: int64(random.IntN(25) - 1)}
			var offset int64
			for range random.IntN(5) {
				offset += int64(random.IntN(3))
				length := int64(random.IntN(5) - 1)
				tc.Entries = append(tc.Entries, extent{offset, length})
				offset += length
			}
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-tar-sparse-dispatch", len(cases), &input) {
		cases[i].Want = got
	}
	file, err := os.CreateTemp("", "golean-tar-sparse-dispatch-*.json")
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
	if err := os.Setenv("GOLEAN_TAR_SPARSE_DISPATCH_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/archive/tar/sparse-dispatch/testdata/sparse_dispatch_test.go"
	if err := check.TestInPackage("archive/tar", "TestGoLeanSparseDispatch", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GNU sparse dispatch and old map parsing on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
