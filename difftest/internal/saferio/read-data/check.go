package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const chunk = 10 << 20

type response struct{ count, status int }
type request struct {
	count int
	off   int64
}

func run() error {
	const dir = "difftest/internal/saferio/read-data/testdata/"
	var input, goInput bytes.Buffer
	var expected []string
	appendCase := func(mode int, count uint64, off int64, script []response, status, length int, calls ...request) {
		fmt.Fprint(&input, mode, " ", strconv.IntSize, " ", count, " ", off)
		fmt.Fprint(&goInput, mode, " ", count, " ", off, " ", len(script))
		for _, step := range script {
			fmt.Fprint(&input, " ", step.count, " ", step.status)
			fmt.Fprint(&goInput, " ", step.count, " ", step.status)
		}
		fmt.Fprintln(&input)
		var want bytes.Buffer
		fmt.Fprint(&want, status, " ", length)
		for _, call := range calls {
			fmt.Fprint(&want, " ", call.count, " ", call.off)
		}
		expected = append(expected, want.String())
		fmt.Fprintln(&goInput, " |", want.String())
	}
	for mode := range 2 {
		for _, count := range []uint64{uint64(math.MaxInt) + 1, math.MaxUint64} {
			appendCase(mode, count, 3, nil, 2, 0)
		}
	}
	appendCase(0, 0, 0, []response{{0, 3}}, 0, 0)
	for _, status := range []int{0, 1, 2, 3} {
		want := status
		if status == 1 {
			want = 0
		}
		appendCase(1, 0, -3, []response{{0, status}}, want, 0, request{0, -3})
	}
	appendCase(0, chunk-1, 0, []response{{0, 1}}, 1, 0, request{chunk - 1, 0})
	appendCase(0, chunk, 0, []response{{chunk, 1}}, 0, chunk, request{chunk, 0})
	appendCase(0, chunk+1, 0, []response{{chunk, 0}, {0, 1}}, 2, 0, request{chunk, 0}, request{1, 0})
	appendCase(0, 2*chunk+1, 0, []response{{chunk, 0}, {chunk, 0}, {1, 3}}, 0, 2*chunk+1,
		request{chunk, 0}, request{chunk, 0}, request{1, 0})
	appendCase(1, chunk-1, -3, []response{{0, 1}}, 1, 0, request{chunk - 1, -3})
	appendCase(1, chunk, -3, []response{{chunk, 1}}, 1, 0, request{chunk, -3})
	appendCase(1, chunk+1, -3, []response{{chunk, 0}, {0, 1}}, 1, 0, request{chunk, -3}, request{1, chunk - 3})
	start := int64(math.MaxInt64 - chunk/2)
	appendCase(1, 2*chunk+1, start, []response{{chunk, 0}, {chunk, 0}, {1, 0}}, 0, 2*chunk+1,
		request{chunk, start}, request{chunk, start + chunk}, request{1, start + 2*chunk})

	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			n := random.IntN(64) + 1
			first := random.IntN(n)
			second := random.IntN(n - first + 1)
			end := random.IntN(3) + 1
			want, length := end, 0
			switch {
			case first+second == n:
				want, length = 0, n
			case end == 1 && first+second > 0:
				want = 2
			}
			appendCase(0, uint64(n), 0, []response{{first, 0}, {second, end}}, want, length,
				request{n, 0}, request{n - first, 0})

			n = random.IntN(65)
			off := int64(random.Uint64())
			read := random.IntN(n + 1)
			status := random.IntN(4)
			if read != n && status == 0 {
				status = 1
			}
			want, length = status, 0
			if status == 0 || (n == 0 && status == 1) {
				want, length = 0, n
			}
			appendCase(1, uint64(n), off, []response{{read, status}}, want, length, request{n, off})
		}
	}

	for i, got := range check.LeanRows("godiff-internal-saferio-read-data", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("row %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-saferio-read-data-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	inputPath := filepath.Join(tmp, "input")
	if err := os.WriteFile(inputPath, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_SAFERIO_READ_DATA_INPUT", inputPath); err != nil {
		return err
	}
	if err := check.TestInPackage("internal/saferio", "TestGoLeanReadData", dir+"probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic Go and Lean read profiles matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
