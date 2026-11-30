package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Kind, HasPointer, Prior, Buckets, Selected int
	Count, Scalar                                    uint64
	Want                                             string
}

func (r fixture) expected() string {
	reused := r.Kind == 1 && r.HasPointer == 1
	prior := r.Prior
	if !reused {
		prior = -1
	}
	length := r.Buckets
	if r.Mode == 1 {
		length = 163
	}
	failed := length == 0
	final := prior
	sameCounts := prior > 0
	fill := uint64(9)
	if !failed && max(prior, 0) != length-1 {
		final, sameCounts, fill = length-1, false, 0
	}
	receipt := "nil"
	if final >= 0 {
		words := make([]string, final)
		for i := range words {
			value := fill
			if r.Mode == 1 {
				value = 0
				if r.Selected == -2 {
					value = r.Count + uint64(i)
				} else if r.Selected == i {
					value = r.Count
				}
			}
			words[i] = strconv.FormatUint(value, 10)
		}
		receipt = "[" + strings.Join(words, ",") + "]"
	}
	return fmt.Sprintf("%t|%t|%t|%d|%d|%s", failed, reused, sameCounts, r.Scalar, length, receipt)
}

func main() {
	f, err := os.CreateTemp("", "golean-histogram-export-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			r := &rows[i]
			r.Want = r.expected()
			must(enc.Encode(r))
			fmt.Fprintln(&input, r.Mode, r.Kind, r.HasPointer, r.Prior, r.Buckets, r.Selected, r.Count, r.Scalar)
		}
		for i, got := range check.LeanRows("godiff-runtime-histogram-export", len(rows), &input) {
			if r := rows[i]; got != r.Want {
				log.Fatalf("%s row %d: Lean %q, want %q", label, i, got, r.Want)
			}
		}
		fmt.Printf("%s: %d Lean receipts\n", label, len(rows))
	}
	var fixed []fixture
	for kind := range 2 {
		for pointer := range 2 {
			for _, prior := range []int{-1, 0, 1, 2, 161, 162, 163} {
				for _, buckets := range []int{0, 1, 2, 3, 162, 163, 164} {
					fixed = append(fixed, fixture{Kind: kind, HasPointer: pointer, Prior: prior, Buckets: buckets, Scalar: math.MaxUint64})
				}
				fixed = append(fixed, fixture{Mode: 1, Kind: kind, HasPointer: pointer, Prior: prior, Selected: -2, Count: math.MaxUint64 - 10, Scalar: math.MaxUint64})
			}
		}
	}
	for selected := range 162 {
		fixed = append(fixed, fixture{Mode: 1, Kind: 1, HasPointer: 1, Prior: 162, Selected: selected, Count: math.MaxUint64})
	}
	compare("boundary and positional cases", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 8 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = fixture{Mode: i % 2, Kind: rng.Intn(2), HasPointer: rng.Intn(2), Prior: rng.Intn(165) - 1,
					Buckets: rng.Intn(165), Selected: rng.Intn(163) - 1, Count: rng.Uint64(), Scalar: rng.Uint64()}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_HISTOGRAM_EXPORT", f.Name()))
	const data = "difftest/runtime/histogram-export/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanHistogramExport", data+"export_test.go", data+"histogram_export_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
