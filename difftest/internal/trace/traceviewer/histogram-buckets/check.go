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
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	First, Second           int64
	Bucket                  int
	Count, Minimum, Maximum int
	Buckets                 []int
	Boundary                int64
}

func spec(tc testCase, divisor float64) testCase {
	for _, duration := range []int64{tc.First, tc.Second} {
		bucket := 0
		if duration > 0 {
			bucket = int(math.Log(float64(duration)) / divisor)
		}
		for len(tc.Buckets) <= bucket {
			tc.Buckets = append(tc.Buckets, 0)
		}
		tc.Buckets[bucket]++
		if tc.Maximum == 0 || bucket < tc.Minimum {
			tc.Minimum = bucket
		}
		tc.Maximum = max(tc.Maximum, bucket)
		tc.Count++
	}
	tc.Boundary = int64(math.Exp(float64(tc.Bucket) * divisor))
	return tc
}

func expFused(dir string) (int, error) {
	if runtime.GOARCH == "arm64" {
		return 0, nil
	}
	if runtime.GOARCH != "amd64" {
		return 0, fmt.Errorf("unmodeled math architecture %s", runtime.GOARCH)
	}
	path := filepath.Join(dir, "exp-profile")
	if err := os.Setenv("GOLEAN_MATH_EXP_PROFILE", path); err != nil {
		return 0, err
	}
	const fixtures = "difftest/math/exp/testdata/"
	if err := check.TestInPackage("math", "TestGoLeanExpProfile", fixtures+"profile_amd64_test.go", fixtures+"observe_profile_amd64_test.go"); err != nil {
		return 0, err
	}
	value, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	fused, err := strconv.ParseBool(string(value))
	if fused {
		return 1, err
	}
	return 0, err
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-traceviewer-histogram-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	fused, err := expFused(dir)
	if err != nil {
		return err
	}
	arm64 := 0
	if runtime.GOARCH == "arm64" {
		arm64 = 1
	}
	divisor := math.Log(math.Pow(10, 1.0/5))
	var input bytes.Buffer
	var cases []testCase
	add := func(first, second int64, bucket int) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", arm64, fused, math.Float64bits(divisor), first, second, bucket)
		cases = append(cases, spec(testCase{First: first, Second: second, Bucket: bucket}, divisor))
	}
	for bucket := -16; bucket <= 90; bucket++ {
		boundary := int64(math.Exp(float64(bucket) * divisor))
		add(boundary-1, boundary, bucket)
		add(boundary+1, boundary-1, bucket)
	}
	add(math.MinInt64, math.MaxInt64, 0)
	add(0, -1, -1)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			bucket := random.IntN(107) - 16
			first, second := int64(random.Uint64()), int64(random.Uint64())
			if random.IntN(2) == 0 {
				first = int64(math.Exp(float64(bucket)*divisor)) + int64(random.IntN(5)) - 2
			}
			add(first, second, bucket)
		}
	}
	for i, got := range check.LeanRows("godiff-traceviewer-histogram-buckets", len(cases), &input) {
		tc := cases[i]
		counts := make([]string, len(tc.Buckets))
		for j, count := range tc.Buckets {
			counts[j] = strconv.Itoa(count)
		}
		if want := fmt.Sprintf("%d:%d:%d:%s|%d", tc.Count, tc.Minimum, tc.Maximum, strings.Join(counts, ","), tc.Boundary); got != want {
			return fmt.Errorf("case %d %+v: Lean returned %q, want %q", i, tc, got, want)
		}
	}
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "cases.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TRACEVIEWER_HISTOGRAM_CASES", path); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/traceviewer/histogram-buckets/testdata/histogram_test.go"
	if err := check.TestInPackage("internal/trace/traceviewer", "TestGoLeanHistogramBuckets", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched histogram updates and minima on %d profiles\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
