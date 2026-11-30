package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const posInf = 0x7ff0000000000000
const negInf = 0xfff0000000000000

type fixture struct {
	D      int64
	Before uint64
	Want   string
}

func boundaryWords() []uint64 {
	out := []uint64{posInf, negInf, negInf}
	for i := range 161 {
		ns := float64(i * 64)
		if i >= 4 {
			ns = math.Ldexp(float64(4+i%4), 5+i/4)
		}
		out = append(out, math.Float64bits(ns/1e9))
	}
	return append(out, posInf)
}

func main() {
	cases := []struct {
		duration int64
		prior    uint64
		want     string
		wrong    string
	}{
		{-1, math.MaxUint64, "0|0", "1|0"},
		{0, math.MaxUint64, "1|0", "1|18446744073709551615"},
		{63, 0, "1|1", "2|1"},
		{64, 17, "2|18", "1|18"},
		{191, 17, "3|18", "4|18"},
		{255, 9, "4|10", "5|10"},
		{256, 9, "5|10", "4|10"},
		{320, 1, "6|2", "5|2"},
		{511, 1, "8|2", "9|2"},
		{512, 1, "9|2", "8|2"},
		{1<<47 - 1, 2, "160|3", "161|3"},
		{1 << 47, math.MaxUint64, "161|0", "160|0"},
		{math.MinInt64, 12, "0|13", "161|13"},
		{math.MaxInt64, 12, "161|13", "160|13"},
	}
	file, err := os.CreateTemp("", "golean-runtime-histogram-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	values := boundaryWords()
	fields := make([]string, len(values))
	for i, value := range values {
		fields[i] = strconv.FormatUint(value, 10)
	}
	wantBoundaries := strings.Join(fields, "|")
	must(enc.Encode(wantBoundaries))
	var input bytes.Buffer
	fmt.Fprintln(&input, 0)
	for _, c := range cases {
		must(enc.Encode(fixture{c.duration, c.prior, c.want}))
		fmt.Fprintln(&input, 1, c.duration, c.prior)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_TIME_HISTOGRAM", file.Name()))
	const data = "difftest/runtime/time-histogram/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanTimeHistogram", data+"export_test.go", data+"time_histogram_test.go"))
	got := check.LeanRows("godiff-runtime-time-histogram", 1+len(cases), &input)
	if got[0] != wantBoundaries {
		log.Fatal("independent boundary words disagree")
	}
	boundaries := strings.Split(got[0], "|")
	for _, mutation := range []struct {
		index int
		word  uint64
	}{
		{0, negInf},
		{1, posInf},
		{2, 0},
		{4, math.Float64bits(64)},
		{4, math.Float64bits(float64(float32(64e-9)))},
		{163, math.Float64bits(float64(1<<46) / 1e9)},
		{164, negInf},
	} {
		if boundaries[mutation.index] == strconv.FormatUint(mutation.word, 10) {
			log.Fatalf("boundary word %d accepted incorrect bits %#x", mutation.index, mutation.word)
		}
	}
	for i, c := range cases {
		if got[i+1] != c.want || got[i+1] == c.wrong {
			log.Fatalf("duration %d: got %q, want %q, mutant %q", c.duration, got[i+1], c.want, c.wrong)
		}
	}
	log.Print("163 independent boundaries, two infinity helpers and 14 recording cases rejected 21 altered outcomes")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
