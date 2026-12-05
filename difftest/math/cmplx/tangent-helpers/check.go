package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type sample struct {
	series bool
	re, im uint64
}

func profile() (int, error) {
	switch runtime.GOARCH {
	case "arm64":
		return 1, nil
	case "amd64":
		info, ok := debug.ReadBuildInfo()
		if !ok {
			return 0, fmt.Errorf("cannot determine tangent helper build profile")
		}
		for _, setting := range info.Settings {
			if setting.Key == "GOAMD64" && (setting.Value == "v3" || setting.Value == "v4") {
				return 1, nil
			}
		}
		return 0, nil
	default:
		return 0, fmt.Errorf("unmodeled tangent helper architecture %s", runtime.GOARCH)
	}
}

func run() error {
	fused, err := profile()
	if err != nil {
		return err
	}
	var input bytes.Buffer
	var cases []sample
	appendCase := func(series bool, re, im uint64) {
		mode := 0
		if series {
			mode = 1
		}
		fmt.Fprintln(&input, mode, fused, re, im)
		cases = append(cases, sample{series, re, im})
	}
	var edges []uint64
	appendCase(false, uint64(1)<<63, 0)
	for _, center := range []float64{0, math.SmallestNonzeroFloat64, math.Pi / 2, math.Pi, 1 << 30,
		0x1p128, 0x1p511, 0x1p1000, math.MaxFloat64} {
		for _, x := range []float64{math.Nextafter(center, 0), center, math.Nextafter(center, math.Inf(1))} {
			if !math.IsInf(x, 0) {
				edges = append(edges, math.Float64bits(x))
				appendCase(false, math.Float64bits(x), 0)
			}
		}
	}
	for _, x := range edges {
		if math.Float64frombits(x) > math.MaxFloat64/2 {
			continue
		}
		for _, y := range []float64{0, math.Copysign(0, -1), math.SmallestNonzeroFloat64, 0.125, -0.125} {
			appendCase(true, x, math.Float64bits(y))
			appendCase(true, x|(1<<63), math.Float64bits(y))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			reducedWord := random.Uint64N(0x7ff0000000000000)
			x := math.Float64bits((random.Float64() - 0.5) * 0x1p32)
			if i%2 == 0 {
				reducedWord = math.Float64bits(random.Float64() * 0x1p31)
				x = random.Uint64N(0x7fe0000000000000) | random.Uint64()&(1<<63)
			}
			y := math.Float64bits(random.Float64()*0.25 - 0.125)
			if i%8 == 3 {
				x = math.Float64bits((float64(random.IntN(10))-4.5)*math.Pi + 0.125*random.Float64())
			}
			appendCase(false, reducedWord, 0)
			appendCase(true, x, y)
		}
	}
	var fixture bytes.Buffer
	for i, word := range check.LeanRows("godiff-cmplx-tangent-helpers", len(cases), &input) {
		c := cases[i]
		fmt.Fprintln(&fixture, c.series, c.re, c.im, word)
	}
	dir, err := os.MkdirTemp("", "golean-cmplx-tangent-helpers-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, fixture.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_CMPLX_TAN_HELPERS_INPUT", path); err != nil {
		return err
	}
	if err := check.TestInPackage("math/cmplx", "TestGoLeanTangentHelpers", "difftest/math/cmplx/tangent-helpers/testdata/probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic direct tangent-helper profiles matched\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
