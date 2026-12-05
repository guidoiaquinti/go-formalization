package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/cmplxprofile"
)

func word(x float64) string {
	if math.IsNaN(x) {
		return "NaN"
	}
	return strconv.FormatUint(math.Float64bits(x), 10)
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func run() error {
	arm, expFused, trigFused, err := cmplxprofile.Native()
	if err != nil {
		return err
	}
	if e := math.Exp(-720); e == 0 || !math.IsInf(0.5/e, 1) {
		return fmt.Errorf("input -720 did not exercise reciprocal overflow after nonzero Exp")
	}
	if math.Exp(-800) != 0 {
		return fmt.Errorf("input -800 did not exercise Exp underflow to zero")
	}
	if !math.IsInf(math.Exp(710), 1) {
		return fmt.Errorf("input 710 did not exercise Exp overflow")
	}
	var goInput, leanInput strings.Builder
	var wants []string
	add := func(x, wantSinh, wantCosh float64) {
		want := word(wantSinh) + " " + word(wantCosh)
		wants = append(wants, want)
		fmt.Fprintln(&goInput, math.Float64bits(x), want)
		fmt.Fprintln(&leanInput, bit(arm), bit(expFused), bit(trigFused), math.Float64bits(x))
	}
	outer := math.Nextafter(0.5, 1)
	for _, x := range []float64{0, math.Copysign(0, -1), 0.5, -0.5} {
		add(x, math.Sinh(x), math.Cosh(x))
	}
	for _, x := range []float64{outer, -outer, 1, -1, 23} {
		exponential := math.Exp(x)
		half := math.Ldexp(exponential, -1)
		reciprocal := 0.5 / exponential
		add(x, half-reciprocal, half+reciprocal)
	}
	infinity := math.Inf(1)
	for _, x := range []float64{-720, -800, -infinity} {
		add(x, -infinity, infinity)
	}
	add(710, infinity, infinity)
	add(infinity, infinity, infinity)
	add(math.NaN(), math.NaN(), math.NaN())
	dir, err := os.MkdirTemp("", "golean-review-sinhcosh-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	profiles := filepath.Join(dir, "profiles")
	if err := os.WriteFile(profiles, []byte(goInput.String()), 0o600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_CMPLX_SINHCOSH_INPUT", profiles); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_CMPLX_SINHCOSH_INPUT")
	if err := check.TestInPackage("math/cmplx", "TestGoLeanSinhcosh",
		"difftest/math/cmplx/sinhcosh/testdata/probe_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-cmplx-sinhcosh-helper", len(wants), strings.NewReader(leanInput.String())) {
		if got != wants[i] {
			return fmt.Errorf("review case %d got %q, want %q", i, got, wants[i])
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
