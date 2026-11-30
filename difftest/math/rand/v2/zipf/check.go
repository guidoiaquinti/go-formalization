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
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	S, V, Imax, H, Inverse uint64
	Words                  []uint64
	Want                   string
}

func fixture(s, v float64, imax uint64, h, inverse float64, words ...uint64) row {
	return row{math.Float64bits(s), math.Float64bits(v), imax, math.Float64bits(h),
		math.Float64bits(inverse), words, ""}
}

func boundaries() []row {
	var cases []row
	for _, s := range []float64{-1, 1, 1.125, 1.25, 2, 4} {
		for _, v := range []float64{-1, math.Nextafter(1, 0), 1, 2, 64} {
			for _, imax := range []uint64{0, 1, 2, 31, 1024} {
				for _, words := range [][]uint64{nil, {0}, {(1 << 53) - 1}, {1 << 52, 3 << 51, 0}} {
					cases = append(cases, fixture(s, v, imax, float64(imax)+0.5, -0.125, words...))
				}
			}
		}
	}
	return cases
}

func nativeProfile() int {
	switch runtime.GOARCH {
	case "arm64":
		return 2
	case "amd64":
		dir, err := os.MkdirTemp("", "golean-zipf-exp-")
		must(err)
		defer os.RemoveAll(dir)
		path := filepath.Join(dir, "profile")
		must(os.Setenv("GOLEAN_MATH_EXP_PROFILE", path))
		const fixtures = "difftest/math/exp/testdata/"
		must(check.TestInPackage("math", "TestGoLeanExpProfile",
			fixtures+"profile_amd64_test.go", fixtures+"observe_profile_amd64_test.go"))
		raw, err := os.ReadFile(path)
		must(err)
		fused, err := strconv.ParseBool(string(raw))
		must(err)
		if fused {
			return 1
		}
		return 0
	default:
		log.Fatalf("unmodeled architecture %s", runtime.GOARCH)
		return 0
	}
}

func main() {
	profile := nativeProfile()
	file, err := os.CreateTemp("", "golean-zipf-*.gob")
	must(err)
	defer os.Remove(file.Name())
	buffer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(buffer)
	compare := func(label string, rows []row) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, profile, " ", c.S, " ", c.V, " ", c.Imax, " ", c.H, " ", c.Inverse)
			for _, word := range c.Words {
				fmt.Fprint(&input, " ", word)
			}
			fmt.Fprintln(&input)
		}
		for i, modeled := range check.LeanRows("godiff-rand-v2-zipf", len(rows), &input) {
			rows[i].Want = modeled
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				s := 1.125 + rng.Float64()*3.875
				v := 1 + rng.Float64()*63
				imax := uint64(rng.Intn(1 << 20))
				if i%4 == 0 {
					v = 1 + rng.Float64()
					imax %= 16
				}
				words := make([]uint64, 1+rng.Intn(5))
				for j := range words {
					words[j] = rng.Uint64()
				}
				hArg := rng.Float64() * (float64(imax) + 1)
				inverseArg := -math.Ldexp(0.5+rng.Float64()/2, -rng.Intn(10))
				rows[i] = fixture(s, v, imax, hArg, inverseArg, words...)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buffer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIPF", file.Name()))
	must(check.TestInPackage("math/rand/v2", "TestGoLeanZipf", "difftest/math/rand/v2/zipf/testdata/zipf_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
