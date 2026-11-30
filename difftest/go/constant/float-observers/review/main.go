package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"go/constant"
	"log"
	"math"
	"math/big"
	"os"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Tag, Exp, Precision int
	N, D, Want          string
}

func ieee(single float32, double float64, exact32, exact64 bool, text string) string {
	return fmt.Sprintf("%d:%t|%d:%t|%s", math.Float32bits(single), exact32, math.Float64bits(double), exact64, text)
}

func main() {
	maxInt := constant.MakeInt64(math.MaxInt64)
	f32, exact32 := constant.Float32Val(maxInt)
	f64, exact64 := constant.Float64Val(maxInt)
	var hostProfile int
	switch runtime.GOARCH {
	case "arm64":
		hostProfile = 1
	case "amd64":
	default:
		log.Fatalf("unsupported conversion profile %s", runtime.GOARCH)
	}
	hostExact := hostProfile == 1
	if f32 != 0x1p63 || f64 != 0x1p63 || exact32 != hostExact || exact64 != hostExact {
		log.Fatalf("MaxInt64 on %s/%s: (%g,%t), (%g,%t)", runtime.GOOS, runtime.GOARCH, f32, exact32, f64, exact64)
	}

	wide := new(big.Int).Lsh(big.NewInt(1), 600)
	wide.Add(wide, new(big.Int).Lsh(big.NewInt(1), 547))
	wide.Add(wide, big.NewInt(1))
	negativeZero := math.Copysign(0, -1)
	cases := []row{
		{0, 0, 63, "9223372036854775807", "1", ""},
		{1, 0, 601, wide.String(), "1", ieee(float32(math.Inf(1)), 0x1p600, false, false, "")},
		{2, 0, 1, "1", "3", ieee(float32(1.0/3), 1.0/3, false, false, "")},
		{3, -4, 2, "3", "1", ieee(0.1875, 0.1875, true, true, "0x.cp-2")},
		{3, -1076, 1, "-1", "1", ieee(float32(negativeZero), negativeZero, false, false, "-0x.8p-1075")},
		{4, 0, 1, "-1", "1", ieee(float32(negativeZero), negativeZero, true, true, "-0")},
		{5, 0, 1, "-1", "1", ieee(float32(math.Inf(-1)), math.Inf(-1), true, true, "-Inf")},
		{6, 0, 1, "1", "1", ieee(0, 0, false, false, "")},
		{7, 0, 1, "1", "1", "panic:true not a Float|panic:true not a Float|"},
	}
	for _, profile := range []int{0, 1} {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprintln(&input, profile, c.Tag, c.N, c.D, c.Exp, c.Precision)
		}
		for i, got := range check.LeanRows("godiff-go-constant-float-observers", len(cases), &input) {
			want := cases[i].Want
			if i == 0 {
				want = ieee(0x1p63, 0x1p63, profile == 1, profile == 1, "")
			}
			if got != want {
				log.Fatalf("profile %d row %d: got %q, want %q", profile, i, got, want)
			}
			fields := strings.Split(got, "|")
			switch i {
			case 0:
				wrong := strings.Split(ieee(0x1p63, 0x1p63, profile != 1, profile != 1, ""), "|")
				if fields[0] == wrong[0] || fields[1] == wrong[1] {
					log.Fatal("profile-independent exactness mutant survived")
				}
			case 1:
				wrongBits := math.Float64bits(0x1p600) + 1
				if fields[1] == fmt.Sprintf("%d:false", wrongBits) {
					log.Fatal("one-step wide integer rounding mutant survived")
				}
			case 2:
				wrong := strings.Split(ieee(float32(1.0/3), 1.0/3, true, true, ""), "|")
				if fields[0] == wrong[0] || fields[1] == wrong[1] {
					log.Fatal("always-exact rational conversion mutant survived")
				}
			case 3:
				if fields[2] == "0.1875" {
					log.Fatal("decimal ExactString mutant survived")
				}
			case 4:
				wrong := strings.Split(ieee(0, 0, false, false, ""), "|")
				if fields[0] == wrong[0] || fields[1] == wrong[1] {
					log.Fatal("underflow that drops the zero sign survived")
				}
			case 5:
				if fields[2] == "0" {
					log.Fatal("ExactString dropping a zero sign survived")
				}
			}
		}
	}
	cases[0].Want = ieee(0x1p63, 0x1p63, hostExact, hostExact, "")
	checkNative(cases)
	fmt.Printf("Nine native fixtures and nine Lean fixtures per profile passed. MaxInt64 on %s/%s returned 2^63 with exact32=%t and exact64=%t. Mutant outcomes rejected for all three declarations.\n", runtime.GOOS, runtime.GOARCH, exact32, exact64)
}

func checkNative(cases []row) {
	file, err := os.CreateTemp("", "constant-float-observers-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	for _, c := range cases {
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_FLOAT_OBSERVERS", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanFloatObservers", "difftest/go/constant/float-observers/testdata/observers_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
