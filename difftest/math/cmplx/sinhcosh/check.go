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

	"github.com/guidoiaquinti/go-formalization/difftest/internal/binary64"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/cmplxprofile"
)

func run() error {
	arm, exp, trig, err := cmplxprofile.Native()
	if err != nil {
		return err
	}
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	observe := func(x float64) string {
		if math.IsNaN(x) {
			return "NaN"
		}
		return strconv.FormatUint(math.Float64bits(x), 10)
	}
	var input, goInput bytes.Buffer
	var expected []string
	appendCase := func(word uint64) {
		x := math.Float64frombits(word)
		var s, c float64
		if math.Abs(x) <= 0.5 {
			s, c = math.Sinh(x), math.Cosh(x)
		} else {
			e := math.Exp(x)
			half, inverse := 0.5*e, 0.5/e
			s, c = half-inverse, half+inverse
		}
		want := observe(s) + " " + observe(c)
		fmt.Fprintln(&input, bit(arm), bit(exp), bit(trig), word)
		fmt.Fprintln(&goInput, word, want)
		expected = append(expected, want)
	}
	for _, word := range binary64.Boundaries() {
		appendCase(word)
	}
	for _, center := range []float64{-745, -710, -0.5, 0.5, 710} {
		for _, x := range []float64{math.Nextafter(center, math.Inf(-1)), center, math.Nextafter(center, math.Inf(1))} {
			appendCase(math.Float64bits(x))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			word := random.Uint64()
			if i%2 == 0 {
				word = math.Float64bits(1500*random.Float64() - 750)
			}
			appendCase(word)
		}
	}
	for i, got := range check.LeanRows("godiff-cmplx-sinhcosh-helper", len(expected), &input) {
		if got != expected[i] {
			return fmt.Errorf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	tmp, err := os.MkdirTemp("", "golean-cmplx-sinhcosh-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	path := filepath.Join(tmp, "input")
	if err := os.WriteFile(path, goInput.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_CMPLX_SINHCOSH_INPUT", path); err != nil {
		return err
	}
	if err := check.TestInPackage("math/cmplx", "TestGoLeanSinhcosh", "difftest/math/cmplx/sinhcosh/testdata/probe_test.go"); err != nil {
		return err
	}
	fmt.Printf("%d deterministic sinhcosh helper profiles matched\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
