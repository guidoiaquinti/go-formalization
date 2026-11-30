package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	D      int64
	Before uint64
	Want   string
}

func cutoffs() []int64 {
	points := []int64{0, 64, 128, 192}
	for base := int64(256); base < 1<<47; base *= 2 {
		for _, numerator := range []int64{4, 5, 6, 7} {
			points = append(points, numerator*(base/4))
		}
	}
	return append(points, 1<<47)
}

func boundaryOutput(points []int64) string {
	positive, negative := math.Float64bits(math.Inf(1)), math.Float64bits(math.Inf(-1))
	values := []uint64{positive, negative, negative}
	for _, point := range points {
		x, _ := big.NewRat(point, 1000000000).Float64()
		values = append(values, math.Float64bits(x))
	}
	values = append(values, positive)
	codes := make([]string, len(values))
	for i, v := range values {
		codes[i] = strconv.FormatUint(v, 10)
	}
	return strings.Join(codes, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-time-histogram-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	points := cutoffs()
	boundaries := boundaryOutput(points)
	if got := check.LeanRows("godiff-runtime-time-histogram", 1, strings.NewReader("0\n"))[0]; got != boundaries {
		log.Fatalf("Lean boundary vector %q, want %q", got, boundaries)
	}
	must(enc.Encode(boundaries))
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for i := range cases {
			c := &cases[i]
			target := sort.Search(len(points), func(i int) bool { return points[i] > c.D })
			c.Want = fmt.Sprintf("%d|%d", target, c.Before+1)
			must(enc.Encode(c))
			fmt.Fprintln(&input, 1, c.D, c.Before)
		}
		for i, got := range check.LeanRows("godiff-runtime-time-histogram", len(cases), &input) {
			if c := cases[i]; got != c.Want {
				log.Fatalf("%s (%+v): Lean %q", label, c, got)
			}
		}
		fmt.Printf("%s: %d Lean histogram receipts\n", label, len(cases))
	}
	var fixed []fixture
	for _, point := range points {
		for _, delta := range []int64{-1, 0, 1} {
			for _, before := range []uint64{0, 15, math.MaxUint64} {
				fixed = append(fixed, fixture{D: point + delta, Before: before})
			}
		}
	}
	fixed = append(fixed, fixture{D: math.MinInt64}, fixture{D: math.MaxInt64})
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]fixture, 20000)
		for i := range cases {
			d := int64(rng.Uint64())
			if i%2 == 0 {
				d = points[rng.Intn(len(points))] + int64(rng.Intn(129)) - 64
			}
			cases[i] = fixture{D: d, Before: rng.Uint64()}
		}
		compare(fmt.Sprintf("seed=%d", seed), cases)
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_TIME_HISTOGRAM", f.Name()))
	const data = "difftest/runtime/time-histogram/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanTimeHistogram", data+"export_test.go", data+"time_histogram_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
